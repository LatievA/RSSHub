package ipc

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"time"

	"RSSHub/internal/domain"
)

// Command represents an IPC command
type Command struct {
	Type   string      `json:"type"`
	Data   interface{} `json:"data"`
	Result chan Result `json:"-"`
}

// Result represents the result of an IPC command
type Result struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Error   string `json:"error"`
}

// SetIntervalData represents data for set-interval command
type SetIntervalData struct {
	Duration time.Duration `json:"duration"`
}

// SetWorkersData represents data for set-workers command
type SetWorkersData struct {
	Workers int `json:"workers"`
}

// Server handles IPC commands
type Server struct {
	aggregator domain.Aggregator
	listener   net.Listener
	socketPath string
	commands   chan Command
	done       chan struct{}
}

// NewServer creates a new IPC server
func NewServer(aggregator domain.Aggregator) *Server {
	socketPath := "/tmp/rsshub.sock"
	return &Server{
		aggregator: aggregator,
		socketPath: socketPath,
		commands:   make(chan Command, 100),
		done:       make(chan struct{}),
	}
}

// Start starts the IPC server
func (s *Server) Start() error {
	// Remove any existing socket file
	if err := os.Remove(s.socketPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to remove existing socket: %w", err)
	}

	// Create the socket directory if it doesn't exist
	if err := os.MkdirAll(filepath.Dir(s.socketPath), 0o755); err != nil {
		return fmt.Errorf("failed to create socket directory: %w", err)
	}

	// Listen on Unix domain socket
	listener, err := net.Listen("unix", s.socketPath)
	if err != nil {
		return fmt.Errorf("failed to listen on socket %s: %w", s.socketPath, err)
	}
	s.listener = listener

	// Set socket permissions so other containers can access it
	if err := os.Chmod(s.socketPath, 0o666); err != nil {
		return fmt.Errorf("failed to set socket permissions: %w", err)
	}

	log.Printf("[IPC] Server started on %s", s.socketPath)

	// Start command processor goroutine
	go s.processCommands()

	// Start accepting connections
	go s.acceptConnections()

	return nil
}

// Stop stops the IPC server
func (s *Server) Stop() error {
	close(s.done)

	if s.listener != nil {
		s.listener.Close()
	}

	// Clean up socket file
	os.Remove(s.socketPath)

	log.Printf("[IPC] Server stopped")
	return nil
}

// acceptConnections accepts incoming connections
func (s *Server) acceptConnections() {
	for {
		select {
		case <-s.done:
			return
		default:
		}

		conn, err := s.listener.Accept()
		if err != nil {
			select {
			case <-s.done:
				return // Server is shutting down
			default:
				log.Printf("[IPC] Error accepting connection: %v", err)
				continue
			}
		}

		go s.handleConnection(conn)
	}
}

// handleConnection handles a single client connection
func (s *Server) handleConnection(conn net.Conn) {
	defer conn.Close()

	var cmd Command
	decoder := json.NewDecoder(conn)
	if err := decoder.Decode(&cmd); err != nil {
		log.Printf("[IPC] Error decoding command: %v", err)
		return
	}

	// Create result channel
	cmd.Result = make(chan Result, 1)

	// Send command for processing
	select {
	case s.commands <- cmd:
		// Wait for result
		result := <-cmd.Result

		// Send result back to client
		encoder := json.NewEncoder(conn)
		if err := encoder.Encode(result); err != nil {
			log.Printf("[IPC] Error encoding result: %v", err)
		}
	case <-time.After(5 * time.Second):
		result := Result{
			Success: false,
			Error:   "command timeout",
		}
		encoder := json.NewEncoder(conn)
		encoder.Encode(result)
	}
}

// processCommands processes incoming commands
func (s *Server) processCommands() {
	for {
		select {
		case <-s.done:
			return
		case cmd := <-s.commands:
			result := s.executeCommand(cmd)
			cmd.Result <- result
		}
	}
}

// executeCommand executes a single command
func (s *Server) executeCommand(cmd Command) Result {
	switch cmd.Type {
	case "set-interval":
		return s.handleSetInterval(cmd.Data)
	case "set-workers":
		return s.handleSetWorkers(cmd.Data)
	default:
		return Result{
			Success: false,
			Error:   fmt.Sprintf("unknown command type: %s", cmd.Type),
		}
	}
}

// handleSetInterval handles set-interval command
func (s *Server) handleSetInterval(data interface{}) Result {
	dataMap, ok := data.(map[string]interface{})
	if !ok {
		return Result{
			Success: false,
			Error:   "invalid data format for set-interval",
		}
	}

	durationStr, ok := dataMap["duration"].(string)
	if !ok {
		return Result{
			Success: false,
			Error:   "duration field missing or invalid",
		}
	}

	duration, err := time.ParseDuration(durationStr)
	if err != nil {
		return Result{
			Success: false,
			Error:   fmt.Sprintf("invalid duration format: %v", err),
		}
	}

	if err := s.aggregator.SetInterval(duration); err != nil {
		return Result{
			Success: false,
			Error:   err.Error(),
		}
	}

	return Result{
		Success: true,
		Message: fmt.Sprintf("Interval changed to %v", duration),
	}
}

// handleSetWorkers handles set-workers command
func (s *Server) handleSetWorkers(data interface{}) Result {
	dataMap, ok := data.(map[string]interface{})
	if !ok {
		return Result{
			Success: false,
			Error:   "invalid data format for set-workers",
		}
	}

	workersFloat, ok := dataMap["workers"].(float64)
	if !ok {
		return Result{
			Success: false,
			Error:   "workers field missing or invalid",
		}
	}

	workers := int(workersFloat)

	if err := s.aggregator.Resize(workers); err != nil {
		return Result{
			Success: false,
			Error:   err.Error(),
		}
	}

	return Result{
		Success: true,
		Message: fmt.Sprintf("Worker count changed to %d", workers),
	}
}
