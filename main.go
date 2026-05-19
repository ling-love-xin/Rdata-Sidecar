// Package main is the entry point for Rdata-Sidecar, a JSON-RPC sidecar service
// for RdataStation that provides JDBC bridging, language server support, and data connectors.
package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/rdatastation/rdata-sidecar/internal/common"
	"github.com/rdatastation/rdata-sidecar/internal/connectorsvc"
	"github.com/rdatastation/rdata-sidecar/internal/jdbc"
	"github.com/rdatastation/rdata-sidecar/internal/lsp"
	"github.com/rdatastation/rdata-sidecar/internal/server"
)

func main() {
	// Parse command-line flags
	debug := flag.Bool("debug", false, "enable debug logging")
	flag.Parse()

	// Initialize logger
	logger := common.NewLogger(*debug)
	logger.Info("Rdata-Sidecar starting", slog.String("version", getVersion()))

	// Create HTTP server
	srv := server.NewServer(logger)

	// Initialize and start modules
	jdbcService := jdbc.NewService(logger)
	lspService := lsp.NewService(logger)
	connectorsService := connectorsvc.NewService(logger)

	// Start all services
	if err := jdbcService.Start(); err != nil {
		logger.Error("failed to start JDBC service", common.FieldError, err)
		os.Exit(1)
	}

	if err := lspService.Start(); err != nil {
		logger.Error("failed to start LSP service", common.FieldError, err)
		os.Exit(1)
	}

	if err := connectorsService.Start(); err != nil {
		logger.Error("failed to start Connectors service", common.FieldError, err)
		os.Exit(1)
	}

	// Register RPC routes for each module
	jdbcService.RegisterRoutes(srv.RegisterHandler)
	lspService.RegisterRoutes(srv.RegisterHandler)
	connectorsService.RegisterRoutes(srv.RegisterHandler)

	// Start HTTP server on random port
	port, err := srv.Start()
	if err != nil {
		logger.Error("failed to start server", common.FieldError, err)
		os.Exit(1)
	}

	// Output port number to stdout for Rust core to read
	// This is the critical Sidecar protocol requirement
	fmt.Println(port)

	logger.Info("server started successfully", common.FieldPort, port)

	// Wait for shutdown signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	logger.Info("shutdown signal received")

	// Gracefully stop all services
	if err := connectorsService.Stop(); err != nil {
		logger.Error("error stopping Connectors service", common.FieldError, err)
	}

	if err := lspService.Stop(); err != nil {
		logger.Error("error stopping LSP service", common.FieldError, err)
	}

	if err := jdbcService.Stop(); err != nil {
		logger.Error("error stopping JDBC service", common.FieldError, err)
	}

	if err := srv.Stop(); err != nil {
		logger.Error("error stopping server", common.FieldError, err)
	}

	logger.Info("Rdata-Sidecar stopped")
}

// getVersion returns the current version of the sidecar
func getVersion() string {
	// This will be set during build via -ldflags
	return "dev"
}
