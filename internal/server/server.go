package server

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"sync"

	"github.com/rdatastation/rdata-sidecar/internal/common"
)

// Server represents the HTTP JSON-RPC server
type Server struct {
	listener net.Listener
	httpSrv  *http.Server
	logger   *slog.Logger
	mux      *http.ServeMux
	handlers map[string]common.HandlerFunc
	mu       sync.RWMutex
}

// NewServer creates a new JSON-RPC server
func NewServer(logger *slog.Logger) *Server {
	mux := http.NewServeMux()
	srv := &Server{
		logger:   logger,
		mux:      mux,
		handlers: make(map[string]common.HandlerFunc),
	}

	// Register the main RPC endpoint
	mux.HandleFunc("/rpc", srv.handleRPC)

	return srv
}

// RegisterHandler registers an RPC method handler
func (s *Server) RegisterHandler(method string, handler common.HandlerFunc) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.handlers[method] = handler
	s.logger.Debug("registered RPC method", "method", method)
}

// Start begins listening on a random available port on localhost
func (s *Server) Start() (int, error) {
	// Listen on localhost with random port (port 0)
	listener, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		return 0, common.WrapError(err, "failed to create listener")
	}
	s.listener = listener

	port := listener.Addr().(*net.TCPAddr).Port
	s.logger.Info("server starting", "port", port)

	s.httpSrv = &http.Server{
		Handler: s.mux,
	}

	// Start serving in a goroutine
	go func() {
		if err := s.httpSrv.Serve(listener); err != nil && err != http.ErrServerClosed {
			s.logger.Error("server error", common.FieldError, err)
		}
	}()

	return port, nil
}

// Stop gracefully shuts down the server
func (s *Server) Stop() error {
	if s.httpSrv != nil {
		ctx, cancel := context.WithTimeout(context.Background(), common.ShutdownTimeout)
		defer cancel()
		return s.httpSrv.Shutdown(ctx)
	}
	return nil
}

// handleRPC processes JSON-RPC requests
func (s *Server) handleRPC(w http.ResponseWriter, r *http.Request) {
	// Only accept POST requests
	if r.Method != http.MethodPost {
		s.sendErrorResponse(w, nil, common.InvalidRequest, "only POST method is allowed", nil)
		return
	}

	// Decode the request
	var req common.JSONRPCRequest
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&req); err != nil {
		s.sendErrorResponse(w, nil, common.ParseError, "invalid JSON", err.Error())
		return
	}

	// Validate JSON-RPC version
	if req.JSONRPC != "2.0" {
		s.sendErrorResponse(w, req.ID, common.InvalidRequest, "invalid JSON-RPC version", nil)
		return
	}

	// Log the request
	s.logger.Debug("received RPC request", "method", req.Method, "id", req.ID)

	// Find and execute the handler
	s.mu.RLock()
	handler, exists := s.handlers[req.Method]
	s.mu.RUnlock()

	if !exists {
		s.sendErrorResponse(w, req.ID, common.MethodNotFound, fmt.Sprintf("method not found: %s", req.Method), nil)
		return
	}

	// Execute the handler
	result, err := handler(r.Context(), req.Params)
	if err != nil {
		// Check if it's already a SidecarError
		if sidecarErr, ok := err.(*common.SidecarError); ok {
			s.sendErrorResponse(w, req.ID, sidecarErr.Code, sidecarErr.Message, sidecarErr.Data)
		} else {
			s.sendErrorResponse(w, req.ID, common.InternalError, "internal error", err.Error())
		}
		return
	}

	// Send success response
	response := common.NewSuccessResponse(result, req.ID)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// sendErrorResponse sends a JSON-RPC error response
func (s *Server) sendErrorResponse(w http.ResponseWriter, id interface{}, code common.ErrorCode, message string, data interface{}) {
	response := common.NewErrorResponse(code, message, data, id)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK) // JSON-RPC always returns 200, errors are in the response body
	json.NewEncoder(w).Encode(response)
}
