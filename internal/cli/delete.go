package cli

import (
	"RSSHub/internal/domain"
	"fmt"
	"os"
)

// DeleteCommand handles deleting RSS feeds
type DeleteCommand struct {
	aggregator domain.Aggregator
}

// NewDeleteCommand creates a new delete command handler
func NewDeleteCommand(aggregator domain.Aggregator) *DeleteCommand {
	return &DeleteCommand{
		aggregator: aggregator,
	}
}

// Execute handles the delete command execution
func (cmd *DeleteCommand) Execute(args []string) error {
	var name string
	
	// Parse command line arguments
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--name":
			if i+1 < len(args) {
				name = args[i+1]
				i++ // Skip the next argument as it's the value
			} else {
				return fmt.Errorf("--name requires a value")
			}
		default:
			// Unknown argument
			fmt.Fprintf(os.Stderr, "Warning: unknown argument %s\n", args[i])
		}
	}
	
	// Validate required arguments
	if name == "" {
		fmt.Fprintf(os.Stderr, "Error: --name is required\n")
		fmt.Fprintf(os.Stderr, "Usage: rsshub delete --name <feed-name>\n")
		return fmt.Errorf("missing required argument: --name")
	}
	
	// Delete the feed using the aggregator
	if err := cmd.aggregator.DeleteFeed(name); err != nil {
		return fmt.Errorf("failed to delete feed: %w", err)
	}
	
	fmt.Printf("Successfully deleted RSS feed: %s\n", name)
	
	return nil
}
