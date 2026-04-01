package daemon

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"os/exec"
	"runtime"
	"time"
)

// Client communicates with the daemon server.
type Client struct {
	Port int
}

// NewClient creates a daemon client.
func NewClient() *Client {
	return &Client{Port: DefaultPort}
}

// Send sends a request to the daemon and returns the response.
func (c *Client) Send(req DaemonRequest) (*DaemonResponse, error) {
	conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", c.Port), 5*time.Second)
	if err != nil {
		return nil, fmt.Errorf("cannot connect to daemon on port %d: %w", c.Port, err)
	}
	defer conn.Close()

	conn.SetDeadline(time.Now().Add(30 * time.Second))

	data, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("cannot serialize request: %w", err)
	}

	_, err = conn.Write(append(data, '\n'))
	if err != nil {
		return nil, fmt.Errorf("cannot send request: %w", err)
	}

	scanner := bufio.NewScanner(conn)
	if !scanner.Scan() {
		return nil, fmt.Errorf("no response from daemon")
	}

	var resp DaemonResponse
	if err := json.Unmarshal(scanner.Bytes(), &resp); err != nil {
		return nil, fmt.Errorf("cannot parse daemon response: %w", err)
	}

	return &resp, nil
}

// Ping checks if the daemon is running.
func (c *Client) Ping() bool {
	resp, err := c.Send(DaemonRequest{Action: "ping"})
	return err == nil && resp.Success
}

// EnsureRunning starts the daemon if it's not already running.
func (c *Client) EnsureRunning() error {
	if c.Ping() {
		return nil
	}

	// Start daemon in background
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/C", "start", "/B", "d365", "daemon", "start")
	} else {
		cmd = exec.Command("d365", "daemon", "start")
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("cannot start daemon: %w", err)
	}

	// Wait for daemon to be ready
	for i := 0; i < 10; i++ {
		time.Sleep(500 * time.Millisecond)
		if c.Ping() {
			return nil
		}
	}

	return fmt.Errorf("daemon started but not responding")
}