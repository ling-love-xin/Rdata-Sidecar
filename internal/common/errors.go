package common

import (
	"fmt"
)

// ErrorCode represents JSON-RPC error codes
type ErrorCode int

const (
	// Standard JSON-RPC error codes
	ParseError     ErrorCode = -32700
	InvalidRequest ErrorCode = -32600
	MethodNotFound ErrorCode = -32601
	InternalError  ErrorCode = -32603

	// Business error codes (-32000 to -32099)
	// JDBC module: -32000 to -32019
	JDBCConnectionError     ErrorCode = -32000
	JDBCQueryError          ErrorCode = -32001
	JDBCInitializationError ErrorCode = -32002

	// LSP module: -32020 to -32039
	LSPFormatError     ErrorCode = -32020
	LSPParseError      ErrorCode = -32021
	LSPCompletionError ErrorCode = -32022

	// Connectors module: -32040 to -32059
	ConnectorNotFoundError   ErrorCode = -32040
	ConnectorConnectionError ErrorCode = -32041
	ConnectorQueryError      ErrorCode = -32042
)

// SidecarError represents a structured error response
type SidecarError struct {
	Code    ErrorCode   `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func (e *SidecarError) Error() string {
	if e.Data != nil {
		return fmt.Sprintf("[%d] %s: %v", e.Code, e.Message, e.Data)
	}
	return fmt.Sprintf("[%d] %s", e.Code, e.Message)
}

// NewSidecarError creates a new SidecarError
func NewSidecarError(code ErrorCode, message string, data interface{}) *SidecarError {
	return &SidecarError{
		Code:    code,
		Message: message,
		Data:    data,
	}
}

// WrapError wraps an error with additional context
func WrapError(err error, message string) error {
	return fmt.Errorf("%s: %w", message, err)
}
