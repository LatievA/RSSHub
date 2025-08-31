package cli

import (
	"fmt"
	"os"
	"time"

	"RSSHub/internal/domain"
	"RSSHub/internal/ipc"
)

// SetIntervalCommand handles changing the fetch interval dynamically
type SetIntervalCommand struct {
	aggregator domain.Aggregator
}

// NewSetIntervalCommand creates a new set-interval command handler
func NewSetIntervalCommand(aggregator domain.Aggregator) *SetIntervalCommand {
	return &SetIntervalCommand{
		aggregator: aggregator,
	}
}

// Execute handles the set-interval command execution
func (cmd *SetIntervalCommand) Execute(args []string) error {
	// Expect the interval as the first argument
	if len(args) == 0 {
		fmt.Fprintf(os.Stderr, "Error: interval duration is required\n")
		fmt.Fprintf(os.Stderr, "Usage: rsshub set-interval <duration>\n")
		fmt.Fprintf(os.Stderr, "Examples:\n")
		fmt.Fprintf(os.Stderr, "  rsshub set-interval 2m\n")
		fmt.Fprintf(os.Stderr, "  rsshub set-interval 30s\n")
		fmt.Fprintf(os.Stderr, "  rsshub set-interval 1h\n")
		return fmt.Errorf("missing required argument: interval duration")
	}

	durationStr := args[0]

	// Parse the duration
	duration, err := time.ParseDuration(durationStr)
	if err != nil {
		return fmt.Errorf("invalid duration format '%s': %w\nExpected format like '2m', '30s', '1h'", durationStr, err)
	}

	// Validate duration is positive
	if duration <= 0 {
		return fmt.Errorf("interval must be positive, got: %v", duration)
	}

	// Validate minimum interval (prevent too frequent requests)
	if duration < 10*time.Second {
		return fmt.Errorf("interval too short: %v (minimum is 10 seconds)", duration)
	}

	// First try to set interval directly (if aggregator is running in this process)
	if err := cmd.aggregator.SetInterval(duration); err != nil {
		// If direct call fails, try IPC to communicate with running aggregator
		client := ipc.NewClient()
		if ipcErr := client.SetInterval(duration); ipcErr != nil {
			return fmt.Errorf("failed to set interval: %w (IPC also failed: %v)", err, ipcErr)
		}
	}

	return nil
}
