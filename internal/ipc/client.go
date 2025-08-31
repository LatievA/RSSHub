package ipc

import (
	"encoding/json"
	"fmt"
	"net"
	"time"
)

// Client handles IPC communication with the server
type Client struct {
	socketPath string
}

// NewClient creates a new IPC client
func NewClient() *Client {
	return &Client{
		socketPath: "/tmp/rsshub.sock",
	}
}

// SendCommand sends a command to the IPC server
func (c *Client) SendCommand(cmdType string, data interface{}) (*Result, error) {
	// Try to connect to the socket
	conn, err := net.DialTimeout("unix", c.socketPath, 5*time.Second)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to running aggregator (is 'rsshub fetch' running?): %w", err)
	}
	defer conn.Close()

	// Create command
	cmd := Command{
		Type: cmdType,
		Data: data,
	}

	// Send command
	encoder := json.NewEncoder(conn)
	if err := encoder.Encode(cmd); err != nil {
		return nil, fmt.Errorf("failed to send command: %w", err)
	}

	// Read result
	var result Result
	decoder := json.NewDecoder(conn)
	if err := decoder.Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to read result: %w", err)
	}

	return &result, nil
}

// SetInterval sends a set-interval command
func (c *Client) SetInterval(duration time.Duration) error {
	data := map[string]interface{}{
		"duration": duration.String(),
	}

	result, err := c.SendCommand("set-interval", data)
	if err != nil {
		return err
	}

	if !result.Success {
		return fmt.Errorf("%s", result.Error)
	}

	fmt.Println(result.Message)
	return nil
}

// SetWorkers sends a set-workers command
func (c *Client) SetWorkers(workers int) error {
	data := map[string]interface{}{
		"workers": workers,
	}

	result, err := c.SendCommand("set-workers", data)
	if err != nil {
		return err
	}

	if !result.Success {
		return fmt.Errorf("%s", result.Error)
	}

	fmt.Println(result.Message)
	return nil
}
