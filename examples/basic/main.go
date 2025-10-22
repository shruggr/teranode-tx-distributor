package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/bsv-blockchain/go-bt/v2"
	"github.com/bsv-blockchain/teranode/ulogger"
	txdistributor "github.com/bsv-blockchain/teranode-tx-distributor"
)

func main() {
	ctx := context.Background()
	logger := ulogger.TestLogger{} // Use your actual logger in production

	// Create distributor with multiple propagation servers
	distributor, err := txdistributor.New(
		ctx,
		logger,
		txdistributor.WithServers([]string{
			"localhost:8081",
			"localhost:8082",
			"localhost:8083",
		}),
		txdistributor.WithRetries(3),
		txdistributor.WithBackoff(1*time.Second),
		txdistributor.WithFailureTolerance(33), // Allow 33% failures
		txdistributor.WithTimeout(30*time.Second),
	)
	if err != nil {
		log.Fatalf("Failed to create distributor: %v", err)
	}

	// Create a simple transaction
	tx := bt.NewTx()

	// Add inputs and outputs to your transaction
	// This is just an example structure - you would build a real transaction here

	fmt.Printf("Distributing transaction to %d servers...\n", len(distributor.GetPropagationGRPCAddresses()))

	// Distribute the transaction
	responses, err := distributor.DistributeTransaction(ctx, tx)

	// Check overall result
	if err != nil {
		fmt.Printf("❌ Distribution failed: %v\n\n", err)
	} else {
		fmt.Printf("✅ Distribution succeeded\n\n")
	}

	// Print detailed results for each server
	fmt.Println("Individual server results:")
	fmt.Println("=" + string(make([]byte, 60)))

	successCount := 0
	failureCount := 0

	for _, resp := range responses {
		if resp.Error != nil {
			failureCount++
			fmt.Printf("❌ %s\n", resp.Addr)
			fmt.Printf("   Error: %v\n", resp.Error)
			fmt.Printf("   Retries: %d\n", resp.Retries)
			fmt.Printf("   Duration: %v\n\n", resp.Duration)
		} else {
			successCount++
			fmt.Printf("✅ %s\n", resp.Addr)
			fmt.Printf("   Success!\n")
			fmt.Printf("   Retries: %d\n", resp.Retries)
			fmt.Printf("   Duration: %v\n\n", resp.Duration)
		}
	}

	// Print summary
	fmt.Println("Summary:")
	fmt.Println("=" + string(make([]byte, 60)))
	fmt.Printf("Total servers: %d\n", len(responses))
	fmt.Printf("Successful: %d\n", successCount)
	fmt.Printf("Failed: %d\n", failureCount)
	if len(responses) > 0 {
		failurePercentage := float64(failureCount) / float64(len(responses)) * 100
		fmt.Printf("Failure rate: %.1f%%\n", failurePercentage)
	}
}
