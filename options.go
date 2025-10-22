package txdistributor

import (
	"fmt"
	"net/url"
	"strings"
	"time"
)

// Option is a functional option for configuring the Distributor.
type Option func(*internalConfig)

// WithServers sets the gRPC addresses of the propagation servers.
// Addresses should be in the format "host:port" (e.g., "localhost:8081").
//
// If HTTP addresses are not explicitly set via WithHTTPAddresses,
// they will be automatically derived from the gRPC addresses by
// converting the port (e.g., "localhost:8081" -> "http://localhost:8082").
func WithServers(addresses []string) Option {
	return func(c *internalConfig) {
		c.grpcAddresses = addresses
	}
}

// WithHTTPAddresses sets the HTTP addresses for the propagation servers.
// These are used as fallback addresses by the propagation client.
//
// If not specified, HTTP addresses will be automatically derived from
// gRPC addresses (port + 1).
func WithHTTPAddresses(addresses []string) Option {
	return func(c *internalConfig) {
		c.httpAddresses = addresses
	}
}

// WithRetries sets the maximum number of retry attempts per server.
// Default is 1 (no retries after initial attempt).
func WithRetries(attempts int32) Option {
	return func(c *internalConfig) {
		c.retryAttempts = attempts
	}
}

// WithBackoff sets the initial backoff duration between retries.
// Backoff increases exponentially on each retry (backoff * 2^retry).
// Default is 1 second.
func WithBackoff(duration time.Duration) Option {
	return func(c *internalConfig) {
		c.backoffDuration = duration
	}
}

// WithFailureTolerance sets the percentage of servers that can fail
// before the entire distribution is considered failed.
//
// For example:
// - 0 (default): All servers must succeed
// - 33: Up to 33% of servers can fail
// - 100: Distribution succeeds even if all servers fail
//
// Note: If all servers fail, the distribution always fails regardless
// of the tolerance setting.
func WithFailureTolerance(percentage int) Option {
	return func(c *internalConfig) {
		c.failureTolerance = percentage
	}
}

// WithTimeout sets the timeout for each individual server submission attempt.
// Default is 30 seconds.
func WithTimeout(duration time.Duration) Option {
	return func(c *internalConfig) {
		c.timeout = duration
	}
}


// WithSecurityLevel sets the gRPC security level.
// 0 = insecure (default), higher values indicate different TLS configurations.
func WithSecurityLevel(level int) Option {
	return func(c *internalConfig) {
		c.securityLevelGRPC = level
	}
}

// WithTracing enables OpenTelemetry tracing for gRPC calls.
func WithTracing(enabled bool) Option {
	return func(c *internalConfig) {
		c.tracingEnabled = enabled
	}
}

// WithPrometheusMetrics enables Prometheus metrics for gRPC calls.
func WithPrometheusMetrics(enabled bool) Option {
	return func(c *internalConfig) {
		c.usePrometheusGRPCMetrics = enabled
	}
}

// WithBatchConfig sets the batch size and timeout for transaction sending.
// A batch size of 0 (default) disables batching.
func WithBatchConfig(batchSize int, batchTimeout int) Option {
	return func(c *internalConfig) {
		c.sendBatchSize = batchSize
		c.sendBatchTimeout = batchTimeout
	}
}

// deriveHTTPAddresses attempts to derive HTTP addresses from gRPC addresses
// by incrementing the port number by 1.
//
// Example: "localhost:8081" -> "http://localhost:8082"
func deriveHTTPAddresses(grpcAddresses []string) ([]string, error) {
	if len(grpcAddresses) == 0 {
		return nil, nil
	}

	httpAddresses := make([]string, 0, len(grpcAddresses))

	for _, grpcAddr := range grpcAddresses {
		// Parse the address
		host := grpcAddr
		port := ""

		// Split host and port
		if idx := strings.LastIndex(grpcAddr, ":"); idx != -1 {
			host = grpcAddr[:idx]
			port = grpcAddr[idx+1:]
		}

		// If no port specified, can't derive HTTP address
		if port == "" {
			return nil, fmt.Errorf("cannot derive HTTP address from gRPC address without port: %s", grpcAddr)
		}

		// Parse port
		var portNum int
		if _, err := fmt.Sscanf(port, "%d", &portNum); err != nil {
			return nil, fmt.Errorf("invalid port in gRPC address %s: %w", grpcAddr, err)
		}

		// Increment port by 1 for HTTP
		httpPort := portNum + 1

		// Construct HTTP URL
		httpAddr := fmt.Sprintf("http://%s:%d", host, httpPort)

		// Validate URL
		if _, err := url.Parse(httpAddr); err != nil {
			return nil, fmt.Errorf("invalid derived HTTP address %s: %w", httpAddr, err)
		}

		httpAddresses = append(httpAddresses, httpAddr)
	}

	return httpAddresses, nil
}
