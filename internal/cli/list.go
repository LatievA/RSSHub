package cli

import (
	"RSSHub/internal/domain"
	"fmt"
	"os"
	"strconv"
)

// ListCommand handles listing RSS feeds
type ListCommand struct {
	aggregator domain.Aggregator
}

// NewListCommand creates a new list command handler
func NewListCommand(aggregator domain.Aggregator) *ListCommand {
	return &ListCommand{
		aggregator: aggregator,
	}
}

// Execute handles the list command execution
func (cmd *ListCommand) Execute(args []string) error {
	var num int = 0 // Default: show all feeds
	
	// Parse command line arguments
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--num":
			if i+1 < len(args) {
				var err error
				num, err = strconv.Atoi(args[i+1])
				if err != nil {
					return fmt.Errorf("invalid number for --num: %s", args[i+1])
				}
				if num <= 0 {
					return fmt.Errorf("--num must be a positive number, got: %d", num)
				}
				i++ // Skip the next argument as it's the value
			} else {
				return fmt.Errorf("--num requires a value")
			}
		default:
			// Unknown argument
			fmt.Fprintf(os.Stderr, "Warning: unknown argument %s\n", args[i])
		}
	}
	
	// List feeds using the aggregator
	if err := cmd.aggregator.ListFeeds(num); err != nil {
		return fmt.Errorf("failed to list feeds: %w", err)
	}
	
	return nil
}
