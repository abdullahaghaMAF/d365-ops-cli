package daemon

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"sync"
	"time"
)

const (
	DefaultPort    = 51365
	IdleTimeout    = 30 * time.Minute
)

// FormState represents the current state of an open form.
type FormState struct {
	FormName   string                 `json:"form_name"`
	Company    string                 `json:"company,omitempty"`
	Fields     map[string]interface{} `json:"fields,omitempty"`
	ActiveTab  string                 `json:"active_tab,omitempty"`
	GridRows   []map[string]interface{} `json:"grid_rows,omitempty"`
	OpenedAt   time.Time              `json:"opened_at"`
}

// DaemonRequest is the message format from client to daemon.
type DaemonRequest struct {
	Action string                 `json:"action"`
	Form   string                 `json:"form,omitempty"`
	Field  string                 `json:"field,omitempty"`
	Value  interface{}            `json:"value,omitempty"`
	Tab    string                 `json:"tab,omitempty"`
	Button string                 `json:"button,omitempty"`
	Filter string                 `json:"filter,omitempty"`
	Row    int                    `json:"row,omitempty"`
	Data   map[string]interface{} `json:"data,omitempty"`
}

// DaemonResponse is the message format from daemon to client.
type DaemonResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// Server manages form sessions over TCP.
type Server struct {
	Port     int
	sessions map[string]*FormState
	mu       sync.RWMutex
	listener net.Listener
	lastActivity time.Time
}

// NewServer creates a new daemon server.
func NewServer(port int) *Server {
	return &Server{
		Port:         port,
		sessions:     make(map[string]*FormState),
		lastActivity: time.Now(),
	}
}

// Start begins listening for connections.
func (s *Server) Start() error {
	var err error
	s.listener, err = net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", s.Port))
	if err != nil {
		return fmt.Errorf("cannot start daemon on port %d: %w", s.Port, err)
	}

	fmt.Printf("Daemon listening on port %d\n", s.Port)

	// Idle timeout goroutine
	go s.idleWatcher()

	for {
		conn, err := s.listener.Accept()
		if err != nil {
			return nil // Listener closed
		}
		go s.handleConnection(conn)
	}
}

// Stop shuts down the daemon.
func (s *Server) Stop() {
	if s.listener != nil {
		s.listener.Close()
	}
}

func (s *Server) idleWatcher() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		s.mu.RLock()
		idle := time.Since(s.lastActivity) > IdleTimeout
		s.mu.RUnlock()

		if idle {
			fmt.Println("Daemon idle timeout — shutting down")
			s.Stop()
			return
		}
	}
}

func (s *Server) handleConnection(conn net.Conn) {
	defer conn.Close()

	s.mu.Lock()
	s.lastActivity = time.Now()
	s.mu.Unlock()

	scanner := bufio.NewScanner(conn)
	if !scanner.Scan() {
		return
	}

	var req DaemonRequest
	if err := json.Unmarshal(scanner.Bytes(), &req); err != nil {
		resp := DaemonResponse{Success: false, Error: "invalid request: " + err.Error()}
		data, _ := json.Marshal(resp)
		conn.Write(append(data, '\n'))
		return
	}

	resp := s.handleRequest(req)
	data, _ := json.Marshal(resp)
	conn.Write(append(data, '\n'))
}

func (s *Server) handleRequest(req DaemonRequest) DaemonResponse {
	switch req.Action {
	case "open":
		return s.openForm(req)
	case "close":
		return s.closeForm(req)
	case "state":
		return s.getState(req)
	case "set":
		return s.setField(req)
	case "click":
		return s.clickButton(req)
	case "lookup":
		return s.lookup(req)
	case "tab":
		return s.switchTab(req)
	case "filter":
		return s.applyFilter(req)
	case "grid-select":
		return s.gridSelect(req)
	case "grid-add":
		return s.gridAdd(req)
	case "grid-remove":
		return s.gridRemove(req)
	case "grid-data":
		return s.gridData(req)
	case "ping":
		return DaemonResponse{Success: true, Data: map[string]string{"status": "alive"}}
	case "shutdown":
		go func() {
			time.Sleep(100 * time.Millisecond)
			s.Stop()
		}()
		return DaemonResponse{Success: true, Data: map[string]string{"status": "shutting_down"}}
	default:
		return DaemonResponse{Success: false, Error: fmt.Sprintf("unknown action: %s", req.Action)}
	}
}

func (s *Server) openForm(req DaemonRequest) DaemonResponse {
	if req.Form == "" {
		return DaemonResponse{Success: false, Error: "form name is required"}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	state := &FormState{
		FormName: req.Form,
		Fields:   make(map[string]interface{}),
		GridRows: make([]map[string]interface{}, 0),
		OpenedAt: time.Now(),
	}

	if company, ok := req.Data["company"]; ok {
		state.Company = fmt.Sprintf("%v", company)
	}

	s.sessions[req.Form] = state

	return DaemonResponse{Success: true, Data: map[string]string{
		"form":   req.Form,
		"status": "opened",
	}}
}

func (s *Server) closeForm(req DaemonRequest) DaemonResponse {
	if req.Form == "" {
		return DaemonResponse{Success: false, Error: "form name is required"}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.sessions[req.Form]; !exists {
		return DaemonResponse{Success: false, Error: fmt.Sprintf("form '%s' is not open", req.Form)}
	}

	delete(s.sessions, req.Form)

	return DaemonResponse{Success: true, Data: map[string]string{
		"form":   req.Form,
		"status": "closed",
	}}
}

func (s *Server) getState(req DaemonRequest) DaemonResponse {
	if req.Form == "" {
		// Return all open forms
		s.mu.RLock()
		defer s.mu.RUnlock()

		forms := make([]string, 0, len(s.sessions))
		for name := range s.sessions {
			forms = append(forms, name)
		}
		return DaemonResponse{Success: true, Data: map[string]interface{}{
			"open_forms": forms,
			"count":      len(forms),
		}}
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	state, exists := s.sessions[req.Form]
	if !exists {
		return DaemonResponse{Success: false, Error: fmt.Sprintf("form '%s' is not open", req.Form)}
	}

	return DaemonResponse{Success: true, Data: state}
}

func (s *Server) setField(req DaemonRequest) DaemonResponse {
	if req.Form == "" || req.Field == "" {
		return DaemonResponse{Success: false, Error: "form and field are required"}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	state, exists := s.sessions[req.Form]
	if !exists {
		return DaemonResponse{Success: false, Error: fmt.Sprintf("form '%s' is not open", req.Form)}
	}

	state.Fields[req.Field] = req.Value

	return DaemonResponse{Success: true, Data: map[string]interface{}{
		"form":  req.Form,
		"field": req.Field,
		"value": req.Value,
	}}
}

func (s *Server) clickButton(req DaemonRequest) DaemonResponse {
	if req.Form == "" || req.Button == "" {
		return DaemonResponse{Success: false, Error: "form and button are required"}
	}

	s.mu.RLock()
	_, exists := s.sessions[req.Form]
	s.mu.RUnlock()

	if !exists {
		return DaemonResponse{Success: false, Error: fmt.Sprintf("form '%s' is not open", req.Form)}
	}

	return DaemonResponse{Success: true, Data: map[string]string{
		"form":   req.Form,
		"button": req.Button,
		"status": "clicked",
	}}
}

func (s *Server) lookup(req DaemonRequest) DaemonResponse {
	if req.Form == "" || req.Field == "" {
		return DaemonResponse{Success: false, Error: "form and field are required"}
	}

	s.mu.RLock()
	_, exists := s.sessions[req.Form]
	s.mu.RUnlock()

	if !exists {
		return DaemonResponse{Success: false, Error: fmt.Sprintf("form '%s' is not open", req.Form)}
	}

	return DaemonResponse{Success: true, Data: map[string]string{
		"form":   req.Form,
		"field":  req.Field,
		"status": "lookup_triggered",
	}}
}

func (s *Server) switchTab(req DaemonRequest) DaemonResponse {
	if req.Form == "" || req.Tab == "" {
		return DaemonResponse{Success: false, Error: "form and tab are required"}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	state, exists := s.sessions[req.Form]
	if !exists {
		return DaemonResponse{Success: false, Error: fmt.Sprintf("form '%s' is not open", req.Form)}
	}

	state.ActiveTab = req.Tab

	return DaemonResponse{Success: true, Data: map[string]string{
		"form": req.Form,
		"tab":  req.Tab,
	}}
}

func (s *Server) applyFilter(req DaemonRequest) DaemonResponse {
	if req.Form == "" || req.Filter == "" {
		return DaemonResponse{Success: false, Error: "form and filter are required"}
	}

	s.mu.RLock()
	_, exists := s.sessions[req.Form]
	s.mu.RUnlock()

	if !exists {
		return DaemonResponse{Success: false, Error: fmt.Sprintf("form '%s' is not open", req.Form)}
	}

	return DaemonResponse{Success: true, Data: map[string]string{
		"form":   req.Form,
		"filter": req.Filter,
		"status": "applied",
	}}
}

func (s *Server) gridSelect(req DaemonRequest) DaemonResponse {
	if req.Form == "" {
		return DaemonResponse{Success: false, Error: "form is required"}
	}

	s.mu.RLock()
	state, exists := s.sessions[req.Form]
	s.mu.RUnlock()

	if !exists {
		return DaemonResponse{Success: false, Error: fmt.Sprintf("form '%s' is not open", req.Form)}
	}

	if req.Row < 0 || req.Row >= len(state.GridRows) {
		return DaemonResponse{Success: false, Error: fmt.Sprintf("row %d out of range (0-%d)", req.Row, len(state.GridRows)-1)}
	}

	return DaemonResponse{Success: true, Data: map[string]interface{}{
		"form": req.Form,
		"row":  req.Row,
		"data": state.GridRows[req.Row],
	}}
}

func (s *Server) gridAdd(req DaemonRequest) DaemonResponse {
	if req.Form == "" || req.Data == nil {
		return DaemonResponse{Success: false, Error: "form and data are required"}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	state, exists := s.sessions[req.Form]
	if !exists {
		return DaemonResponse{Success: false, Error: fmt.Sprintf("form '%s' is not open", req.Form)}
	}

	state.GridRows = append(state.GridRows, req.Data)

	return DaemonResponse{Success: true, Data: map[string]interface{}{
		"form":  req.Form,
		"row":   len(state.GridRows) - 1,
		"count": len(state.GridRows),
	}}
}

func (s *Server) gridRemove(req DaemonRequest) DaemonResponse {
	if req.Form == "" {
		return DaemonResponse{Success: false, Error: "form is required"}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	state, exists := s.sessions[req.Form]
	if !exists {
		return DaemonResponse{Success: false, Error: fmt.Sprintf("form '%s' is not open", req.Form)}
	}

	if req.Row < 0 || req.Row >= len(state.GridRows) {
		return DaemonResponse{Success: false, Error: fmt.Sprintf("row %d out of range", req.Row)}
	}

	state.GridRows = append(state.GridRows[:req.Row], state.GridRows[req.Row+1:]...)

	return DaemonResponse{Success: true, Data: map[string]interface{}{
		"form":  req.Form,
		"row":   req.Row,
		"count": len(state.GridRows),
	}}
}

func (s *Server) gridData(req DaemonRequest) DaemonResponse {
	if req.Form == "" {
		return DaemonResponse{Success: false, Error: "form is required"}
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	state, exists := s.sessions[req.Form]
	if !exists {
		return DaemonResponse{Success: false, Error: fmt.Sprintf("form '%s' is not open", req.Form)}
	}

	return DaemonResponse{Success: true, Data: map[string]interface{}{
		"form":  req.Form,
		"rows":  state.GridRows,
		"count": len(state.GridRows),
	}}
}