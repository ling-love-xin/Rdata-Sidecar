package common

// Service defines the interface that all modules must implement
type Service interface {
	// Name returns the service name for logging and identification
	Name() string

	// Start initializes and starts the service
	Start() error

	// Stop gracefully shuts down the service
	Stop() error
}
