package txdistributor

import (
	"github.com/bsv-blockchain/go-bt/v2"
	"github.com/bsv-blockchain/teranode/errors"
)

// CreateTestTransaction creates a test Bitcoin transaction
func CreateTestTransaction() *bt.Tx {
	return bt.NewTx()
}

// CreateTestTransactionWithTxID creates a test transaction with a specific pattern for predictable TxID
func CreateTestTransactionWithTxID(seed byte) *bt.Tx {
	tx := bt.NewTx()
	tx.Version = uint32(seed)
	return tx
}

// ErrorSimulator provides utility functions for simulating various error conditions
type ErrorSimulator struct{}

// CreateTxInvalidError creates a transaction invalid error for testing
func (e *ErrorSimulator) CreateTxInvalidError() error {
	return errors.NewTxInvalidError("test transaction invalid")
}

// CreateNetworkError creates a network error for testing
func (e *ErrorSimulator) CreateNetworkError() error {
	return errors.NewNetworkError("test network error")
}

// CreateProcessingError creates a processing error for testing
func (e *ErrorSimulator) CreateProcessingError() error {
	return errors.NewProcessingError("test processing error")
}

// CreateTimeoutError creates a timeout error for testing
func (e *ErrorSimulator) CreateTimeoutError() error {
	return errors.NewNetworkError("test timeout error")
}
