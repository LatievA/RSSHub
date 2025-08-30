package cli

import (
	"RSSHub/internal/domain"
	"fmt"
	"os"
)

// Command interface for all CLI commands
type Command interface {
	Execute(args []string) error
}

// Runner handles CLI command parsing and routing
type Runner struct {
	aggregator domain.Aggregator
	commands   map[string]Command
}

// NewRunner creates a new CLI runner
func NewRunner(aggregator domain.Aggregator) *Runner {
	runner := &Runner{
		aggregator: aggregator,
		commands:   make(map[string]Command),
	}
	
	// Register all commands
	runner.commands["add"] = NewAddCommand(aggregator)
	runner.commands["fetch"] = NewFetchCommand(aggregator)
	runner.commands["list"] = NewListCommand(aggregator)
	runner.commands["delete"] = NewDeleteCommand(aggregator)
	runner.commands["articles"] = NewArticlesCommand(aggregator)
	runner.commands["set-interval"] = NewSetIntervalCommand(aggregator)
	runner.commands["set-workers"] = NewSetWorkersCommand(aggregator)
	
	return runner
}

// Run parses command line arguments and executes the appropriate command
func (r *Runner) Run(args []string) error {
	if len(args) == 0 {
		r.printHelp()
		return nil
	}
	
	// Handle help flags
	if args[0] == "--help" || args[0] == "-h" || args[0] == "help" {
		r.printHelp()
		return nil
	}
	
	// Get the command
	commandName := args[0]
	commandArgs := args[1:]
	
	// Find and execute the command
	if command, exists := r.commands[commandName]; exists {
		return command.Execute(commandArgs)
	}
	
	// Unknown command
	fmt.Fprintf(os.Stderr, "Unknown command: %s\n\n", commandName)
	r.printHelp()
	return fmt.Errorf("unknown command: %s", commandName)
}

// printHelp displays usage information
func (r *Runner) printHelp() {
	fmt.Println("Usage:")
	fmt.Println("  rsshub COMMAND [OPTIONS]")
	fmt.Println()
	fmt.Println("Common Commands:")
	fmt.Println("  add             add new RSS feed")
	fmt.Println("  set-interval    set RSS fetch interval")
	fmt.Println("  set-workers     set number of workers")
	fmt.Println("  list            list available RSS feeds")
	fmt.Println("  delete          delete RSS feed")
	fmt.Println("  articles        show latest articles")
	fmt.Println("  fetch           starts the background process that periodically fetches and processes RSS feeds using a worker pool")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  rsshub add --name \"tech-crunch\" --url \"https://techcrunch.com/feed/\"")
	fmt.Println("  rsshub fetch")
	fmt.Println("  rsshub list --num 5")
	fmt.Println("  rsshub delete --name \"tech-crunch\"")
	fmt.Println("  rsshub articles --feed-name \"tech-crunch\" --num 5")
	fmt.Println("  rsshub set-interval 2m")
	fmt.Println("  rsshub set-workers 5")
	fmt.Println()
	fmt.Println("For more information on a specific command:")
	fmt.Println("  rsshub COMMAND --help")
}
