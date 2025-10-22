package txdistributor

import (
	"context"
	"sync"
	"time"

	"github.com/bsv-blockchain/go-bt/v2"
	"github.com/bsv-blockchain/teranode/errors"
	"github.com/bsv-blockchain/teranode/services/propagation"
	"github.com/bsv-blockchain/teranode/ulogger"
	"github.com/bsv-blockchain/teranode/util"
	"github.com/bsv-blockchain/teranode/util/tracing"
	"github.com/ordishs/gocore"
)

// New creates a new Distributor with the given options.
//
// At minimum, WithServers must be provided to specify the propagation server addresses.
// If HTTP addresses are not specified via WithHTTPAddresses, they will be automatically
// derived from the gRPC addresses.
//
// Example:
//
//	distributor, err := txdistributor.New(
//	    ctx,
//	    logger,
//	    txdistributor.WithServers([]string{"localhost:8081", "localhost:8082"}),
//	    txdistributor.WithRetries(3),
//	    txdistributor.WithFailureTolerance(33),
//	)
func New(ctx context.Context, logger ulogger.Logger, opts ...Option) (*Distributor, error) {
	config := newDefaultConfig()
	config.ctx = ctx
	config.logger = logger

	for _, opt := range opts {
		opt(config)
	}

	if len(config.grpcAddresses) == 0 {
		return nil, errors.NewServiceError(errMsgNoServers)
	}

	if len(config.httpAddresses) == 0 {
		derivedHTTP, err := deriveHTTPAddresses(config.grpcAddresses)
		if err != nil {
			return nil, errors.NewServiceError("failed to derive HTTP addresses: %v", err)
		}
		if len(derivedHTTP) == 0 {
			return nil, errors.NewServiceError(errMsgNoHTTPAddresses)
		}
		config.httpAddresses = derivedHTTP
	}

	propagationServers, err := getPropagationServers(config)
	if err != nil {
		return nil, err
	}

	d := &Distributor{
		logger:             config.logger,
		propagationServers: propagationServers,
		attempts:           config.retryAttempts,
		backoff:            config.backoffDuration,
		failureTolerance:   config.failureTolerance,
		timeout:            config.timeout,
		config:             config,
	}

	return d, nil
}

// getPropagationServers creates propagation clients for all configured addresses.
func getPropagationServers(config *internalConfig) (map[string]*propagation.Client, error) {
	addresses := config.grpcAddresses

	if len(addresses) == 0 {
		return nil, errors.NewServiceError(errMsgNoServers)
	}

	propagationServers := make(map[string]*propagation.Client)
	tSettings := config.toTeranodeSettings()

	for _, address := range addresses {
		pConn, err := util.GetGRPCClient(config.ctx, address, &util.ConnectionOptions{
			MaxRetries: config.grpcMaxRetries,
		}, tSettings)
		if err != nil {
			return nil, errors.NewServiceError(errMsgCreateGRPCClient, address, err)
		}

		propagationServers[address], err = propagation.NewClient(config.ctx, config.logger, tSettings, pConn)
		if err != nil {
			return nil, errors.NewServiceError(errMsgCreateClient, address, err)
		}
	}

	return propagationServers, nil
}

// DistributeTransaction distributes a transaction to all configured propagation servers concurrently.
//
// It returns a slice of Response objects, one for each server, containing the result of each
// submission attempt. If the number of failed servers exceeds the configured failure tolerance,
// an error is returned along with the detailed responses.
//
// The method implements retry logic with exponential backoff for transient failures, but will
// not retry transactions that are marked as invalid (ErrTxInvalid).
func (d *Distributor) DistributeTransaction(ctx context.Context, tx *bt.Tx) ([]*Response, error) {
	start := time.Now()

	stat := gocore.NewStat("Distributor:DistributeTransaction")

	ctx, span, endSpan := tracing.Tracer("txdistributor").Start(ctx, "Distributor:DistributeTransaction")
	defer endSpan()

	var wg sync.WaitGroup

	responseWrapperCh := make(chan *Response, len(d.propagationServers))

	timeout := d.timeout

	for addr, propagationServer := range d.propagationServers {
		address := addr
		propagationServerClient := propagationServer

		wg.Add(1)

		go func(address string, propagationServerClient *propagation.Client) {
			var err error

			ctx, _, endSpan1 := tracing.Tracer("txdistributor").Start(ctx, "Distributor:DistributeTransaction")
			defer endSpan1(err)

			start1, stat1, ctx1 := tracing.NewStatFromContext(ctx, addr, stat)
			defer func() {
				wg.Done()
				stat1.AddTime(start1)
			}()

			var retries int32

			backoff := d.backoff

			for {
				ctx1, cancel := context.WithTimeout(ctx1, timeout)
				err = propagationServerClient.ProcessTransaction(ctx1, tx)

				cancel()

				if err == nil {
					responseWrapperCh <- &Response{
						Addr:     address,
						Retries:  retries,
						Duration: time.Since(start),
					}

					break
				} else {
					if errors.Is(err, errors.ErrTxInvalid) {
						responseWrapperCh <- &Response{
							Addr:     address,
							Retries:  0,
							Duration: time.Since(start),
							Error:    err,
						}

						break
					}

					deadline, _ := ctx1.Deadline()
					d.logger.Warnf(errMsgSendTransaction, tx.TxIDChainHash().String(), address, time.Until(deadline), time.Since(start), err)

					if retries < d.attempts {
						retries++

						time.Sleep(backoff)

						backoff *= 2
					} else {
						responseWrapperCh <- &Response{
							Addr:     address,
							Retries:  retries,
							Duration: time.Since(start),
							Error:    err,
						}

						break
					}
				}
			}
		}(address, propagationServerClient)
	}

	wg.Wait()

	close(responseWrapperCh)

	responses := make([]*Response, len(d.propagationServers))

	var i int

	errorCount := 0

	var errs []error

	for rw := range responseWrapperCh {
		responses[i] = rw
		i++

		if rw.Error != nil {
			errs = append(errs, errors.NewServiceError(errMsgAddress, rw.Addr, rw.Error))
			errorCount++
		}
	}

	failurePercentage := float32(errorCount) / float32(len(d.propagationServers)) * 100
	if failurePercentage > float32(d.failureTolerance) || errorCount == len(d.propagationServers) {
		err := errors.NewProcessingError(errMsgSendToServers, tx.TxIDChainHash().String(), failurePercentage, errs)
		span.RecordError(err)

		return responses, err
	} else if errorCount > 0 {
		d.logger.Errorf(errMsgDistributing, tx.TxIDChainHash().String(), errs)
	}

	return responses, nil
}

// GetPropagationGRPCAddresses returns the list of gRPC addresses configured for this Distributor.
func (d *Distributor) GetPropagationGRPCAddresses() []string {
	addresses := make([]string, 0, len(d.propagationServers))
	for addr := range d.propagationServers {
		addresses = append(addresses, addr)
	}

	return addresses
}

// TriggerBatcher triggers the batcher on all propagation servers.
// This forces any pending batched transactions to be sent immediately.
func (d *Distributor) TriggerBatcher() {
	for _, propagationServer := range d.propagationServers {
		propagationServer.TriggerBatcher()
	}
}

// Clone returns a new instance of the Distributor with the same configuration,
// but with new connections to the propagation servers.
func (d *Distributor) Clone() (*Distributor, error) {
	propagationServers, err := getPropagationServers(d.config)
	if err != nil {
		return nil, err
	}

	newDist := &Distributor{
		logger:             d.logger,
		propagationServers: propagationServers,
		attempts:           d.attempts,
		backoff:            d.backoff,
		failureTolerance:   d.failureTolerance,
		timeout:            d.timeout,
		config:             d.config,
	}

	return newDist, nil
}
