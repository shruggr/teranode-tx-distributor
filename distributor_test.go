package txdistributor

import (
	"context"
	"testing"
	"time"

	"github.com/bsv-blockchain/teranode/services/propagation"
	"github.com/bsv-blockchain/teranode/ulogger"
	"github.com/stretchr/testify/assert"
)

func TestOptions(t *testing.T) {
	t.Run("WithBackoff", func(t *testing.T) {
		backoff := 5 * time.Second
		config := newDefaultConfig()
		opt := WithBackoff(backoff)
		opt(config)
		assert.Equal(t, backoff, config.backoffDuration)
	})

	t.Run("WithRetries", func(t *testing.T) {
		attempts := int32(3)
		config := newDefaultConfig()
		opt := WithRetries(attempts)
		opt(config)
		assert.Equal(t, attempts, config.retryAttempts)
	})

	t.Run("WithFailureTolerance", func(t *testing.T) {
		tolerance := 25
		config := newDefaultConfig()
		opt := WithFailureTolerance(tolerance)
		opt(config)
		assert.Equal(t, tolerance, config.failureTolerance)
	})

	t.Run("WithTimeout", func(t *testing.T) {
		timeout := 10 * time.Second
		config := newDefaultConfig()
		opt := WithTimeout(timeout)
		opt(config)
		assert.Equal(t, timeout, config.timeout)
	})
}

func TestNew_NoServers(t *testing.T) {
	ctx := context.Background()
	logger := ulogger.TestLogger{}
	distributor, err := New(ctx, logger)
	assert.Error(t, err)
	assert.Nil(t, distributor)
	assert.Contains(t, err.Error(), errMsgNoServers)
}

func TestNew_InvalidGRPCAddress(t *testing.T) {
	ctx := context.Background()
	logger := ulogger.TestLogger{}
	// Address without port - should fail to derive HTTP address
	distributor, err := New(ctx, logger,
		WithServers([]string{"localhost"}),
	)
	assert.Error(t, err)
	assert.Nil(t, distributor)
}

func TestDistributor_GetPropagationGRPCAddresses(t *testing.T) {
	// Create a distributor with empty propagation servers for testing
	d := &Distributor{
		propagationServers: map[string]*propagation.Client{
			"server1": nil,
			"server2": nil,
		},
	}

	addresses := d.GetPropagationGRPCAddresses()
	assert.Len(t, addresses, 2)
	assert.Contains(t, addresses, "server1")
	assert.Contains(t, addresses, "server2")
}

func TestDistributor_GetPropagationGRPCAddresses_Empty(t *testing.T) {
	d := &Distributor{
		propagationServers: make(map[string]*propagation.Client),
	}

	addresses := d.GetPropagationGRPCAddresses()
	assert.Empty(t, addresses)
	assert.Len(t, addresses, 0)
}

func TestDistributor_TriggerBatcher(t *testing.T) {
	d := &Distributor{
		propagationServers: make(map[string]*propagation.Client),
	}

	// Should not panic with empty propagation servers
	assert.NotPanics(t, func() {
		d.TriggerBatcher()
	})
}

func TestDistributor_TriggerBatcher_NilMap(t *testing.T) {
	d := &Distributor{
		propagationServers: nil,
	}

	// Should not panic with nil map
	assert.NotPanics(t, func() {
		d.TriggerBatcher()
	})
}

func TestResponse_Structure(t *testing.T) {
	t.Run("Response with no error", func(t *testing.T) {
		rw := &Response{
			Addr:     "test-server",
			Duration: 100 * time.Millisecond,
			Retries:  2,
		}

		assert.Equal(t, "test-server", rw.Addr)
		assert.Equal(t, 100*time.Millisecond, rw.Duration)
		assert.Equal(t, int32(2), rw.Retries)
		assert.NoError(t, rw.Error)
	})

	t.Run("Response with error", func(t *testing.T) {
		simulator := &ErrorSimulator{}
		err := simulator.CreateProcessingError()

		rw := &Response{
			Addr:     "test-server",
			Duration: 100 * time.Millisecond,
			Retries:  3,
			Error:    err,
		}

		assert.Equal(t, "test-server", rw.Addr)
		assert.Equal(t, 100*time.Millisecond, rw.Duration)
		assert.Equal(t, int32(3), rw.Retries)
		assert.Error(t, rw.Error)
	})
}

func TestConstants(t *testing.T) {
	t.Run("Error message constants exist", func(t *testing.T) {
		assert.NotEmpty(t, errMsgCreateGRPCClient)
		assert.NotEmpty(t, errMsgCreateClient)
		assert.NotEmpty(t, errMsgConnecting)
		assert.NotEmpty(t, errMsgSendTransaction)
		assert.NotEmpty(t, errMsgSendToServers)
		assert.NotEmpty(t, errMsgDistributing)
		assert.NotEmpty(t, errMsgNoServers)
		assert.NotEmpty(t, errMsgAddress)
	})

	t.Run("Default values", func(t *testing.T) {
		assert.Equal(t, int32(1), DefaultRetryAttempts)
		assert.Equal(t, 1*time.Second, DefaultBackoff)
		assert.Equal(t, 0, DefaultFailureTolerance)
		assert.Equal(t, 30*time.Second, DefaultTimeout)
		assert.Equal(t, 0, DefaultSecurityLevel)
		assert.Equal(t, 3, DefaultGRPCMaxRetries)
		assert.Equal(t, 1*time.Second, DefaultGRPCRetryBackoff)
	})
}

func TestCreateTestTransaction(t *testing.T) {
	t.Run("Basic transaction creation", func(t *testing.T) {
		tx := CreateTestTransaction()
		assert.NotNil(t, tx)
		assert.NotEmpty(t, tx.TxID())
	})

	t.Run("Transaction with TxID variation", func(t *testing.T) {
		tx1 := CreateTestTransactionWithTxID(1)
		tx2 := CreateTestTransactionWithTxID(2)

		assert.NotNil(t, tx1)
		assert.NotNil(t, tx2)
		assert.NotEqual(t, tx1.TxID(), tx2.TxID())
		assert.Equal(t, uint32(1), tx1.Version)
		assert.Equal(t, uint32(2), tx2.Version)
	})
}

func TestErrorSimulator(t *testing.T) {
	simulator := &ErrorSimulator{}

	t.Run("TxInvalidError", func(t *testing.T) {
		err := simulator.CreateTxInvalidError()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "test transaction invalid")
	})

	t.Run("NetworkError", func(t *testing.T) {
		err := simulator.CreateNetworkError()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "test network error")
	})

	t.Run("ProcessingError", func(t *testing.T) {
		err := simulator.CreateProcessingError()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "test processing error")
	})

	t.Run("TimeoutError", func(t *testing.T) {
		err := simulator.CreateTimeoutError()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "test timeout error")
	})
}

func TestDeriveHTTPAddresses(t *testing.T) {
	t.Run("Valid gRPC addresses", func(t *testing.T) {
		grpcAddrs := []string{"localhost:8081", "localhost:8082"}
		httpAddrs, err := deriveHTTPAddresses(grpcAddrs)
		assert.NoError(t, err)
		assert.Len(t, httpAddrs, 2)
		assert.Equal(t, "http://localhost:8082", httpAddrs[0])
		assert.Equal(t, "http://localhost:8083", httpAddrs[1])
	})

	t.Run("Empty addresses", func(t *testing.T) {
		httpAddrs, err := deriveHTTPAddresses([]string{})
		assert.NoError(t, err)
		assert.Nil(t, httpAddrs)
	})

	t.Run("Address without port", func(t *testing.T) {
		grpcAddrs := []string{"localhost"}
		httpAddrs, err := deriveHTTPAddresses(grpcAddrs)
		assert.Error(t, err)
		assert.Nil(t, httpAddrs)
		assert.Contains(t, err.Error(), "cannot derive HTTP address")
	})

	t.Run("Invalid port", func(t *testing.T) {
		grpcAddrs := []string{"localhost:abc"}
		httpAddrs, err := deriveHTTPAddresses(grpcAddrs)
		assert.Error(t, err)
		assert.Nil(t, httpAddrs)
		assert.Contains(t, err.Error(), "invalid port")
	})
}

func TestInternalConfig_ToTeranodeSettings(t *testing.T) {
	config := newDefaultConfig()
	config.grpcAddresses = []string{"localhost:8081"}
	config.httpAddresses = []string{"http://localhost:8082"}
	config.retryAttempts = 3
	config.failureTolerance = 25
	config.timeout = 15 * time.Second

	tSettings := config.toTeranodeSettings()

	assert.NotNil(t, tSettings)
	assert.Equal(t, config.grpcAddresses, tSettings.Propagation.GRPCAddresses)
	assert.Equal(t, config.httpAddresses, tSettings.Propagation.HTTPAddresses)
	assert.Equal(t, config.securityLevelGRPC, tSettings.SecurityLevelGRPC)
	assert.Equal(t, config.tracingEnabled, tSettings.TracingEnabled)
	assert.Equal(t, config.grpcMaxRetries, tSettings.GRPCMaxRetries)
}
