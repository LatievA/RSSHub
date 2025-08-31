package cli

import (
	"fmt"
	"os"
	"strconv"

	"RSSHub/internal/domain"
	"RSSHub/internal/ipc"
)

// SetWorkersCommand handles changing the number of workers dynamically
type SetWorkersCommand struct {
	aggregator domain.Aggregator
}

// NewSetWorkersCommand creates a new set-workers command handler
func NewSetWorkersCommand(aggregator domain.Aggregator) *SetWorkersCommand {
	return &SetWorkersCommand{
		aggregator: aggregator,
	}
}

// Execute handles the set-workers command execution
func (cmd *SetWorkersCommand) Execute(args []string) error {
	// Expect the number of workers as the first argument
	if len(args) == 0 {
		fmt.Fprintf(os.Stderr, "Error: number of workers is required\n")
		fmt.Fprintf(os.Stderr, "Usage: rsshub set-workers <number>\n")
		fmt.Fprintf(os.Stderr, "Examples:\n")
		fmt.Fprintf(os.Stderr, "  rsshub set-workers 5\n")
		fmt.Fprintf(os.Stderr, "  rsshub set-workers 10\n")
		return fmt.Errorf("missing required argument: number of workers")
	}

	workersStr := args[0]

	// Parse the number of workers
	workers, err := strconv.Atoi(workersStr)
	if err != nil {
		return fmt.Errorf("invalid number format '%s': %w", workersStr, err)
	}

	// Validate number of workers
	if workers <= 0 {
		return fmt.Errorf("number of workers must be positive, got: %d", workers)
	}

	// Validate maximum number of workers (prevent resource exhaustion)
	if workers > 50 {
		return fmt.Errorf("too many workers: %d (maximum is 50)", workers)
	}

	// First try to resize directly (if aggregator is running in this process)
	if err := cmd.aggregator.Resize(workers); err != nil {
		// If direct call fails, try IPC to communicate with running aggregator
		client := ipc.NewClient()
		if ipcErr := client.SetWorkers(workers); ipcErr != nil {
			return fmt.Errorf("failed to resize worker pool: %w (IPC also failed: %v)", err, ipcErr)
		}
	}

	return nil
}
