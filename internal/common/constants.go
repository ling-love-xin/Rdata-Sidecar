package common

import "time"

const (
	// ShutdownTimeout is the maximum time to wait for graceful shutdown
	ShutdownTimeout = 5 * time.Second

	// Source value for all logs
	FieldSource    = "source"
	FieldComponent = "component"
	FieldMethod    = "method"
	FieldPort      = "port"
	FieldError     = "error"
)

// Source value for all logs
const SourceGoSidecar = "go-sidecar"
