package cli

import (
	"RSSHub/internal/domain"
	"fmt"
	"os"
	"strings"
)

// AddCommand handles adding new RSS feeds
type AddCommand struct {
	aggregator domain.Aggregator
}

// NewAddCommand creates a new add command handler
func NewAddCommand(aggregator domain.Aggregator) *AddCommand {
	return &AddCommand{
		aggregator: aggregator,
	}
}

// Execute handles the add command execution
func (cmd *AddCommand) Execute(args []string) error {
	var name, url string
	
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
		case "--url":
			if i+1 < len(args) {
				url = args[i+1]
				i++ // Skip the next argument as it's the value
			} else {
				return fmt.Errorf("--url requires a value")
			}
		}
	}
	
	// Validate required arguments
	if name == "" {
		fmt.Fprintf(os.Stderr, "Error: --name is required\n")
		fmt.Fprintf(os.Stderr, "Usage: rsshub add --name <feed-name> --url <feed-url>\n")
		return fmt.Errorf("missing required argument: --name")
	}
	
	if url == "" {
		fmt.Fprintf(os.Stderr, "Error: --url is required\n")
		fmt.Fprintf(os.Stderr, "Usage: rsshub add --name <feed-name> --url <feed-url>\n")
		return fmt.Errorf("missing required argument: --url")
	}
	
	// Validate URL format (basic check)
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		return fmt.Errorf("invalid URL format: %s (must start with http:// or https://)", url)
	}
	
	// Add the feed using the aggregator
	if err := cmd.aggregator.AddFeed(name, url); err != nil {
		return fmt.Errorf("failed to add feed: %w", err)
	}
	
	fmt.Printf("Successfully added RSS feed: %s\n", name)
	fmt.Printf("URL: %s\n", url)
	
	return nil
}
