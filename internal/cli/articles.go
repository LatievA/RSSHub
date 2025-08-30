package cli

import (
	"RSSHub/internal/domain"
	"fmt"
	"os"
	"strconv"
)

// ArticlesCommand handles showing articles from RSS feeds
type ArticlesCommand struct {
	aggregator domain.Aggregator
}

// NewArticlesCommand creates a new articles command handler
func NewArticlesCommand(aggregator domain.Aggregator) *ArticlesCommand {
	return &ArticlesCommand{
		aggregator: aggregator,
	}
}

// Execute handles the articles command execution
func (cmd *ArticlesCommand) Execute(args []string) error {
	var feedName string
	var num int = 3 // Default: show 3 articles
	
	// Parse command line arguments
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--feed-name":
			if i+1 < len(args) {
				feedName = args[i+1]
				i++ // Skip the next argument as it's the value
			} else {
				return fmt.Errorf("--feed-name requires a value")
			}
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
	
	// Validate required arguments
	if feedName == "" {
		fmt.Fprintf(os.Stderr, "Error: --feed-name is required\n")
		fmt.Fprintf(os.Stderr, "Usage: rsshub articles --feed-name <feed-name> [--num <number>]\n")
		return fmt.Errorf("missing required argument: --feed-name")
	}
	
	// Show articles using the aggregator
	if err := cmd.aggregator.ListArticles(feedName, num); err != nil {
		return fmt.Errorf("failed to list articles: %w", err)
	}
	
	return nil
}
