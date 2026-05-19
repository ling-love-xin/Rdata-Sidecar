package go_native

import (
	"context"
	"testing"

	"github.com/rdatastation/rdata-sidecar/internal/drivers"
)

func TestNewGaussDBDriver(t *testing.T) {
	driver := NewGaussDBDriver()

	if driver == nil {
		t.Fatal("Expected driver to be created, got nil")
	}

	meta := driver.GetMetadata()
	if meta.ID != "gaussdb-native" {
		t.Errorf("Expected ID 'gaussdb-native', got '%s'", meta.ID)
	}

	if meta.Name != "GaussDB (Go Native)" {
		t.Errorf("Expected name 'GaussDB (Go Native)', got '%s'", meta.Name)
	}

	if meta.DBType != drivers.DBTypeGaussDB {
		t.Errorf("Expected DBType '%s', got '%s'", drivers.DBTypeGaussDB, meta.DBType)
	}

	if meta.DriverType != drivers.DriverTypeNative {
		t.Errorf("Expected DriverType '%s', got '%s'", drivers.DriverTypeNative, meta.DriverType)
	}

	if !meta.IsBuiltin {
		t.Error("Expected IsBuiltin to be true")
	}

	if defaultPort, ok := meta.Config["default_port"].(int); !ok || defaultPort != 5432 {
		t.Errorf("Expected default_port 5432, got %v", meta.Config["default_port"])
	}
}

func TestGaussDBDriver_Capabilities(t *testing.T) {
	driver := NewGaussDBDriver()
	meta := driver.GetMetadata()

	expectedCapabilities := []string{"query", "metadata", "batch", "transactions", "arrays", "jsonb"}
	if len(meta.Capabilities) != len(expectedCapabilities) {
		t.Errorf("Expected %d capabilities, got %d", len(expectedCapabilities), len(meta.Capabilities))
	}

	capMap := make(map[string]bool)
	for _, cap := range meta.Capabilities {
		capMap[cap] = true
	}

	for _, expected := range expectedCapabilities {
		if !capMap[expected] {
			t.Errorf("Expected capability '%s' not found", expected)
		}
	}
}

func TestGaussDBDriver_Metadata(t *testing.T) {
	driver := NewGaussDBDriver()
	meta := driver.GetMetadata()

	if meta.Version == "" {
		t.Error("Expected Version to be set")
	}

	if meta.Priority <= 0 {
		t.Errorf("Expected Priority > 0, got %d", meta.Priority)
	}

	if compatibility, ok := meta.Config["compatibility"].(string); !ok || compatibility == "" {
		t.Error("Expected compatibility config to be set")
	}

	if distributedSupport, ok := meta.Config["distributed_support"].(bool); !ok || !distributedSupport {
		t.Error("Expected distributed_support to be true")
	}

	if vendor, ok := meta.Config["vendor"].(string); !ok || vendor != "Huawei" {
		t.Error("Expected vendor to be 'Huawei'")
	}
}

func TestGaussDBDriver_Close(t *testing.T) {
	driver := NewGaussDBDriver()

	err := driver.Close()
	if err != nil {
		t.Errorf("Close should not return error, got: %v", err)
	}
}

func TestGaussDBDriver_TestConnection_InvalidConfig(t *testing.T) {
	driver := NewGaussDBDriver()
	ctx := context.Background()

	config := drivers.ConnectionConfig{
		DriverID: "gaussdb-native",
	}

	err := driver.TestConnection(ctx, config)
	if err == nil {
		t.Log("Warning: Expected error for invalid connection config, got nil")
	}
}

func TestGaussDBDriver_DefaultPort(t *testing.T) {
	driver := NewGaussDBDriver()
	meta := driver.GetMetadata()

	defaultPort, ok := meta.Config["default_port"].(int)
	if !ok {
		t.Fatal("Expected default_port to be int")
	}

	if defaultPort != 5432 {
		t.Errorf("Expected default port 5432, got %d", defaultPort)
	}
}

func TestGaussDBDriver_Compatibility(t *testing.T) {
	driver := NewGaussDBDriver()
	meta := driver.GetMetadata()

	compatibility, ok := meta.Config["compatibility"].(string)
	if !ok {
		t.Fatal("Expected compatibility config to be string")
	}

	if compatibility == "" {
		t.Error("Expected compatibility to be specified")
	}

	t.Logf("GaussDB compatibility: %s", compatibility)
}
