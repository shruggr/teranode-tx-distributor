# teranode-tx-distributor

A standalone Go library for distributing Bitcoin SV transactions to multiple propagation service instances with fault tolerance, retry logic, and failure handling.

This library was extracted from the Teranode RPC service to provide a reusable, settings-independent transaction distribution solution that can be used by any BSV application.

## Features

- **Multi-server distribution**: Concurrent submission to multiple propagation services
- **Fault tolerance**: Configurable failure tolerance allowing partial success scenarios
- **Retry logic**: Exponential backoff retry mechanism for transient failures
- **Performance tracking**: Detailed response information including duration and retry counts per server
- **Context support**: Full context cancellation and timeout support
- **Thread-safe**: Safe for concurrent use across multiple goroutines

## Installation

```bash
go get github.com/bsv-blockchain/teranode-tx-distributor
```

## Quick Start

```go
package main

import (
    "context"
    "fmt"
    "time"

    "github.com/bsv-blockchain/go-bt/v2"
    "github.com/bsv-blockchain/teranode/ulogger"
    txdistributor "github.com/bsv-blockchain/teranode-tx-distributor"
)

func main() {
    ctx := context.Background()
    logger := ulogger.TestLogger{} // Or your actual logger

    // Create distributor
    distributor, err := txdistributor.New(
        ctx,
        logger,
        txdistributor.WithServers([]string{
            "localhost:8081",
            "localhost:8082",
            "localhost:8083",
        }),
        txdistributor.WithRetries(3),
        txdistributor.WithBackoff(1 * time.Second),
        txdistributor.WithFailureTolerance(33), // 33% can fail
        txdistributor.WithTimeout(30 * time.Second),
    )
    if err != nil {
        panic(err)
    }

    // Create and build your transaction
    tx := bt.NewTx()
    // ... build transaction ...

    // Distribute to all servers
    responses, err := distributor.DistributeTransaction(context.Background(), tx)
    if err != nil {
        fmt.Printf("Distribution failed: %v\n", err)
    }

    // Check individual results
    for _, resp := range responses {
        if resp.Error != nil {
            fmt.Printf("Server %s failed: %v (retries: %d)\n",
                resp.Addr, resp.Error, resp.Retries)
        } else {
            fmt.Printf("Server %s succeeded in %v (retries: %d)\n",
                resp.Addr, resp.Duration, resp.Retries)
        }
    }
}
```

## Configuration Options

### Required

- **WithServers([]string)**: Propagation service gRPC addresses (required)

### Optional

- **WithHTTPAddresses([]string)**: HTTP fallback addresses (auto-derived from gRPC addresses if not specified)
- **WithRetries(int32)**: Maximum retry attempts per server (default: 1)
- **WithBackoff(time.Duration)**: Initial backoff duration, doubles on each retry (default: 1s)
- **WithFailureTolerance(int)**: Percentage of servers that can fail (default: 0)
- **WithTimeout(time.Duration)**: Timeout per server attempt (default: 30s)
- **WithLogger(ulogger.Logger)**: Logger instance (default: no-op logger)
- **WithContext(context.Context)**: Context for client creation (default: Background)
- **WithSecurityLevel(int)**: gRPC security level (default: 0/insecure)
- **WithTracing(bool)**: Enable OpenTelemetry tracing
- **WithPrometheusMetrics(bool)**: Enable Prometheus metrics
- **WithBatchConfig(int, int)**: Batch size and timeout for transaction sending

## API Reference

### New

```go
func New(opts ...Option) (*Distributor, error)
```

Creates a new Distributor with the given options. At minimum, `WithServers` must be provided.

### DistributeTransaction

```go
func (d *Distributor) DistributeTransaction(ctx context.Context, tx *bt.Tx) ([]*Response, error)
```

Distributes a transaction to all configured servers concurrently. Returns detailed responses for each server.

### Response Type

```go
type Response struct {
    Addr     string        // Address of propagation service
    Duration time.Duration // Time taken for this submission
    Retries  int32         // Number of retries performed
    Error    error         // Error if submission failed
}
```

### Additional Methods

```go
func (d *Distributor) GetPropagationGRPCAddresses() []string
func (d *Distributor) TriggerBatcher()
func (d *Distributor) Clone() (*Distributor, error)
```

## Failure Tolerance

The `WithFailureTolerance` option controls how many servers can fail before the entire distribution is considered failed:

- **0** (default): All servers must succeed
- **33**: Up to 33% of servers can fail and distribution still succeeds
- **100**: Distribution succeeds even if all servers fail (not recommended)

Note: If **all** servers fail, the distribution always fails regardless of the tolerance setting.

## Retry Logic

Retries use exponential backoff:
- Initial attempt
- Wait `backoff` duration
- Retry, then wait `backoff * 2`
- Retry, then wait `backoff * 4`
- And so on...

Transactions that are marked as invalid (`ErrTxInvalid`) are **never retried** as they will always fail.

## HTTP Address Derivation

If HTTP addresses are not explicitly provided via `WithHTTPAddresses`, they are automatically derived from gRPC addresses by incrementing the port by 1:

- `localhost:8081` → `http://localhost:8082`
- `localhost:8082` → `http://localhost:8083`

You can override this behavior by explicitly setting HTTP addresses.

## Examples

See the [examples](./examples) directory for more usage examples.

## Testing

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run benchmarks
go test -bench=. ./...
```

## Contributing

See [CONTRIBUTING.md](./CONTRIBUTING.md) for contribution guidelines.

## License

This project is licensed under the Open BSV License Version 6. See [LICENSE](./LICENSE) for details.

## Related Projects

- [Teranode](https://github.com/bsv-blockchain/teranode) - Bitcoin SV node implementation
- [go-bt](https://github.com/bsv-blockchain/go-bt) - Bitcoin transaction library

## Support

- [Open an issue](https://github.com/bsv-blockchain/teranode-tx-distributor/issues)
- [BSV Blockchain Documentation](https://docs.bsvblockchain.org/)
