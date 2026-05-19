package common

import (
	"context"
	"encoding/json"
)

// HandlerFunc defines the signature for RPC method handlers
type HandlerFunc func(ctx context.Context, params json.RawMessage) (interface{}, error)

// JSONRPCRequest represents a JSON-RPC 2.0 request
type JSONRPCRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
	ID      interface{}     `json:"id"`
}

// JSONRPCResponse represents a JSON-RPC 2.0 success response
type JSONRPCResponse struct {
	JSONRPC string      `json:"jsonrpc"`
	Result  interface{} `json:"result"`
	ID      interface{} `json:"id"`
}

// JSONRPCErrorResponse represents a JSON-RPC 2.0 error response
type JSONRPCErrorResponse struct {
	JSONRPC string        `json:"jsonrpc"`
	Error   *SidecarError `json:"error"`
	ID      interface{}   `json:"id"`
}

// NewRequest creates a new JSON-RPC request
func NewRequest(method string, params interface{}, id interface{}) (*JSONRPCRequest, error) {
	var rawParams json.RawMessage
	if params != nil {
		var err error
		rawParams, err = json.Marshal(params)
		if err != nil {
			return nil, WrapError(err, "failed to marshal params")
		}
	}

	return &JSONRPCRequest{
		JSONRPC: "2.0",
		Method:  method,
		Params:  rawParams,
		ID:      id,
	}, nil
}

// NewSuccessResponse creates a new JSON-RPC success response
func NewSuccessResponse(result interface{}, id interface{}) *JSONRPCResponse {
	return &JSONRPCResponse{
		JSONRPC: "2.0",
		Result:  result,
		ID:      id,
	}
}

// NewErrorResponse creates a new JSON-RPC error response
func NewErrorResponse(code ErrorCode, message string, data interface{}, id interface{}) *JSONRPCErrorResponse {
	return &JSONRPCErrorResponse{
		JSONRPC: "2.0",
		Error:   NewSidecarError(code, message, data),
		ID:      id,
	}
}
