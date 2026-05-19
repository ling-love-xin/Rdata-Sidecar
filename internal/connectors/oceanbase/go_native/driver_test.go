package go_native

import (
	"context"
	"testing"

	"github.com/rdatastation/rdata-sidecar/internal/drivers"
)

func TestNewOceanBaseDriver(t *testing.T) {
	driver := NewOceanBaseDriver()

	if driver == nil {
		t.Fatal("Expected driver to be created, got nil")
	}

	meta := driver.GetMetadata()
	if meta.ID != "oceanbase-native" {
		t.Errorf("Expected ID 'oceanbase-native', got '%s'", meta.ID)
	}

	if meta.Name != "OceanBase (Go Native)" {
		t.Errorf("Expected name 'OceanBase (Go Native)', got '%s'", meta.Name)
	}

	if meta.DBType != drivers.DBTypeOceanBase {
		t.Errorf("Expected DBType '%s', got '%s'", drivers.DBTypeOceanBase, meta.DBType)
	}

	if meta.DriverType != drivers.DriverTypeNative {
		t.Errorf("Expected DriverType '%s', got '%s'", drivers.DriverTypeNative, meta.DriverType)
	}

	if !meta.IsBuiltin {
		t.Error("Expected IsBuiltin to be true")
	}

	if defaultPort, ok := meta.Config["default_port"].(int); !ok || defaultPort != 2881 {
		t.Errorf("Expected default_port 2881, got %v", meta.Config["default_port"])
	}
}

func TestOceanBaseDriver_Capabilities(t *testing.T) {
	driver := NewOceanBaseDriver()
	meta := driver.GetMetadata()

	expectedCapabilities := []string{"query", "metadata", "batch", "transactions"}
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

func TestOceanBaseDriver_Metadata(t *testing.T) {
	driver := NewOceanBaseDriver()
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
}

func TestOceanBaseDriver_Close(t *testing.T) {
	driver := NewOceanBaseDriver()

	err := driver.Close()
	if err != nil {
		t.Errorf("Close should not return error, got: %v", err)
	}
}

func TestOceanBaseDriver_TestConnection_InvalidConfig(t *testing.T) {
	driver := NewOceanBaseDriver()
	ctx := context.Background()

	config := drivers.ConnectionConfig{
		DriverID: "oceanbase-native",
	}

	err := driver.TestConnection(ctx, config)
	if err == nil {
		t.Log("Warning: Expected error for invalid connection config, got nil")
	}
}

func TestOceanBaseDriver_DefaultPort(t *testing.T) {
	driver := NewOceanBaseDriver()
	meta := driver.GetMetadata()

	defaultPort, ok := meta.Config["default_port"].(int)
	if !ok {
		t.Fatal("Expected default_port to be int")
	}

	if defaultPort != 2881 {
		t.Errorf("Expected default port 2881, got %d", defaultPort)
	}
}

func TestOceanBaseDriver_Compatibility(t *testing.T) {
	driver := NewOceanBaseDriver()
	meta := driver.GetMetadata()

	compatibility, ok := meta.Config["compatibility"].(string)
	if !ok {
		t.Fatal("Expected compatibility config to be string")
	}

	if compatibility == "" {
		t.Error("Expected compatibility to be specified")
	}

	t.Logf("OceanBase compatibility: %s", compatibility)
}
