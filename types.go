// Package txdistributor provides reliable transaction distribution to multiple
// propagation service instances with fault tolerance, retry logic, and failure handling.
//
// This library enables concurrent submission of Bitcoin SV transactions to multiple
// propagation services, handling partial failures gracefully and providing detailed
// response information for each server.
//
// Example usage:
//
//	distributor, err := txdistributor.New(
//	    txdistributor.WithServers([]string{
//	        "localhost:8081",
//	        "localhost:8082",
//	    }),
//	    txdistributor.WithRetries(3),
//	    txdistributor.WithBackoff(1 * time.Second),
//	    txdistributor.WithFailureTolerance(33),
//	)
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	responses, err := distributor.DistributeTransaction(ctx, tx)
package txdistributor

import (
	"context"
	"time"

	"github.com/bsv-blockchain/teranode/services/propagation"
	"github.com/bsv-blockchain/teranode/settings"
	"github.com/bsv-blockchain/teranode/ulogger"
)

// Response contains the result of submitting a transaction to a single propagation service.
type Response struct {
	Addr     string        `json:"addr"`               // Address of propagation service
	Duration time.Duration `json:"duration"`           // Time taken for this submission
	Retries  int32         `json:"retries"`            // Number of retries performed
	Error    error         `json:"error,omitempty"`    // Error if submission failed
}

// internalConfig holds the internal configuration for the Distributor.
// This is not exported - users configure via functional options.
type internalConfig struct {
	// Required configuration
	grpcAddresses []string
	httpAddresses []string

	// Retry and failure handling
	retryAttempts    int32
	backoffDuration  time.Duration
	failureTolerance int
	timeout          time.Duration

	// gRPC configuration (with defaults)
	securityLevelGRPC        int
	tracingEnabled           bool
	usePrometheusGRPCMetrics bool
	grpcMaxRetries           int
	grpcRetryBackoff         time.Duration

	// Propagation client configuration
	sendBatchSize    int
	sendBatchTimeout int

	// Logger and context
	logger ulogger.Logger
	ctx    context.Context
}

// Default configuration values
const (
	DefaultRetryAttempts    = int32(1)
	DefaultBackoff          = 1 * time.Second
	DefaultFailureTolerance = 0  // Fail if any server fails
	DefaultTimeout          = 30 * time.Second
	DefaultSecurityLevel    = 0  // Insecure
	DefaultGRPCMaxRetries   = 3
	DefaultGRPCRetryBackoff = 1 * time.Second
	DefaultSendBatchSize    = 0  // No batching
	DefaultSendBatchTimeout = 0
)

// Error message constants
const (
	errMsgCreateGRPCClient = "error creating grpc client for propagation server %s"
	errMsgCreateClient     = "error creating client for propagation server %s"
	errMsgConnecting       = "error connecting to propagation server %s"
	errMsgSendTransaction  = "error sending transaction %s to %s failed (deadline %s, duration %s), retrying: %v"
	errMsgSendToServers    = "error sending transaction %s to %.2f%% of the propagation servers: %v"
	errMsgDistributing     = "error(s) distributing transaction %s: %v"
	errMsgNoServers        = "no propagation server addresses found"
	errMsgNoHTTPAddresses  = "no HTTP addresses configured and could not derive from gRPC addresses"
	errMsgAddress          = "address %s"
)

// toTeranodeSettings converts internal config to teranode settings structure.
// This is used internally to interface with teranode's propagation client.
func (c *internalConfig) toTeranodeSettings() *settings.Settings {
	return &settings.Settings{
		SecurityLevelGRPC:        c.securityLevelGRPC,
		TracingEnabled:           c.tracingEnabled,
		UsePrometheusGRPCMetrics: c.usePrometheusGRPCMetrics,
		GRPCMaxRetries:           c.grpcMaxRetries,
		GRPCRetryBackoff:         c.grpcRetryBackoff,
		Propagation: settings.PropagationSettings{
			GRPCAddresses:    c.grpcAddresses,
			HTTPAddresses:    c.httpAddresses,
			SendBatchSize:    c.sendBatchSize,
			SendBatchTimeout: c.sendBatchTimeout,
		},
	}
}

// newDefaultConfig creates a new configuration with default values.
// Note: logger and ctx are set by the New() function from required parameters.
func newDefaultConfig() *internalConfig {
	return &internalConfig{
		retryAttempts:            DefaultRetryAttempts,
		backoffDuration:          DefaultBackoff,
		failureTolerance:         DefaultFailureTolerance,
		timeout:                  DefaultTimeout,
		securityLevelGRPC:        DefaultSecurityLevel,
		tracingEnabled:           false,
		usePrometheusGRPCMetrics: false,
		grpcMaxRetries:           DefaultGRPCMaxRetries,
		grpcRetryBackoff:         DefaultGRPCRetryBackoff,
		sendBatchSize:            DefaultSendBatchSize,
		sendBatchTimeout:         DefaultSendBatchTimeout,
	}
}

// Distributor manages reliable transaction propagation to multiple propagation service instances.
type Distributor struct {
	logger             ulogger.Logger
	propagationServers map[string]*propagation.Client
	attempts           int32
	backoff            time.Duration
	failureTolerance   int
	timeout            time.Duration
	config             *internalConfig
}
