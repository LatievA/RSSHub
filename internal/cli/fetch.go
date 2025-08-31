package cli

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"RSSHub/internal/domain"
	"RSSHub/internal/ipc"
)

// FetchCommand handles starting the background feed processing
type FetchCommand struct {
	aggregator domain.Aggregator
}

// NewFetchCommand creates a new fetch command handler
func NewFetchCommand(aggregator domain.Aggregator) *FetchCommand {
	return &FetchCommand{
		aggregator: aggregator,
	}
}

// Execute handles the fetch command execution
func (cmd *FetchCommand) Execute(args []string) error {
	// Create context that can be cancelled by signals
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	// Start IPC server for handling set-interval and set-workers commands
	ipcServer := ipc.NewServer(cmd.aggregator)
	if err := ipcServer.Start(); err != nil {
		return fmt.Errorf("failed to start IPC server: %w", err)
	}
	defer ipcServer.Stop()

	// Start the aggregator
	if err := cmd.aggregator.Start(ctx); err != nil {
		return fmt.Errorf("failed to start aggregator: %w", err)
	}

	// Wait for interrupt signal
	fmt.Println("Press Ctrl+C to stop...")
	<-ctx.Done()

	// Graceful shutdown
	fmt.Println("\nShutting down gracefully...")

	var wg sync.WaitGroup
	wg.Add(1)

	// Stop the aggregator
	if err := cmd.aggregator.Stop(cancel, &wg); err != nil {
		fmt.Fprintf(os.Stderr, "Error during shutdown: %v\n", err)
		return err
	}

	// Wait for graceful shutdown to complete
	wg.Wait()

	return nil
}
