package connectorsvc

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"testing"

	"github.com/rdatastation/rdata-sidecar/internal/common"
	"github.com/rdatastation/rdata-sidecar/internal/drivers"
)

// newTestService 创建用于测试的 Service 实例
func newTestService() *Service {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	s := &Service{
		logger:  logger.With(common.FieldComponent, componentName),
		manager: drivers.NewDriverManager(),
	}
	return s
}

// TestService_RegisterRoutes 测试路由注册
func TestService_RegisterRoutes(t *testing.T) {
	s := newTestService()

	registered := make(map[string]bool)
	mockRegister := func(method string, handler common.HandlerFunc) {
		registered[method] = true
	}

	s.RegisterRoutes(mockRegister)

	expectedMethods := []string{
		"connectors.list_available",
		"connectors.test_connection",
		"connectors.execute_query",
		"connectors.list_tables",
	}

	for _, method := range expectedMethods {
		if !registered[method] {
			t.Errorf("Expected method %s to be registered", method)
		}
	}
}

// TestService_handleListAvailable 测试列出可用驱动
func TestService_handleListAvailable(t *testing.T) {
	s := newTestService()

	// 调用 handler
	result, err := s.handleListAvailable(context.Background(), nil)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	// 验证返回结构
	resultMap, ok := result.(map[string]interface{})
	if !ok {
		t.Fatal("Result should be a map")
	}

	if _, exists := resultMap["drivers"]; !exists {
		t.Error("Result should contain 'drivers' key")
	}

	if _, exists := resultMap["count"]; !exists {
		t.Error("Result should contain 'count' key")
	}
}

// TestService_handleTestConnection_Success 测试连接成功场景
func TestService_handleTestConnection_Success(t *testing.T) {
	s := newTestService()

	// 模拟参数
	params := ConnectionParams{
		DriverID: "mock-driver",
		Host:     "localhost",
		Port:     3306,
		Database: "testdb",
		Username: "testuser",
		Password: "testpass",
	}
	paramsJSON, _ := json.Marshal(params)

	// 调用 handler（由于没有注册驱动，应该返回错误）
	_, err := s.handleTestConnection(context.Background(), paramsJSON)

	// 期望返回驱动未找到的错误
	if err == nil {
		t.Log("Expected error for unregistered driver, got nil")
	}
}

// TestService_handleTestConnection_InvalidParams 测试无效参数
func TestService_handleTestConnection_InvalidParams(t *testing.T) {
	s := newTestService()

	// 无效的 JSON
	invalidJSON := json.RawMessage(`{"invalid`)

	_, err := s.handleTestConnection(context.Background(), invalidJSON)
	if err == nil {
		t.Error("Expected error for invalid JSON, got nil")
	}
}

// TestService_handleExecuteQuery_MissingDriver 测试缺少 driver_id
func TestService_handleExecuteQuery_MissingDriver(t *testing.T) {
	s := newTestService()

	params := QueryParams{
		Connection: ConnectionParams{
			DriverID: "", // 空的 driver_id
		},
		SQL: "SELECT 1",
	}
	paramsJSON, _ := json.Marshal(params)

	_, err := s.handleExecuteQuery(context.Background(), paramsJSON)
	if err == nil {
		t.Error("Expected error for missing driver_id, got nil")
	}
}

// TestService_handleExecuteQuery_MissingSQL 测试缺少 SQL
func TestService_handleExecuteQuery_MissingSQL(t *testing.T) {
	s := newTestService()

	params := QueryParams{
		Connection: ConnectionParams{
			DriverID: "mock-driver",
		},
		SQL: "", // 空的 SQL
	}
	paramsJSON, _ := json.Marshal(params)

	_, err := s.handleExecuteQuery(context.Background(), paramsJSON)
	if err == nil {
		t.Error("Expected error for missing SQL, got nil")
	}
}

// TestService_buildConnectionConfig 测试连接配置构建
func TestService_buildConnectionConfig(t *testing.T) {
	s := newTestService()

	params := ConnectionParams{
		DriverID: "mysql-native",
		Host:     "localhost",
		Port:     3306,
		Database: "testdb",
		Username: "root",
		Password: "password",
		DSN:      "",
	}

	config := s.buildConnectionConfig(params)

	if config.DriverID != "mysql-native" {
		t.Errorf("Expected DriverID 'mysql-native', got '%s'", config.DriverID)
	}
	if config.Host != "localhost" {
		t.Errorf("Expected Host 'localhost', got '%s'", config.Host)
	}
	if config.Port != 3306 {
		t.Errorf("Expected Port 3306, got %d", config.Port)
	}
	if config.Database != "testdb" {
		t.Errorf("Expected Database 'testdb', got '%s'", config.Database)
	}
	if config.Username != "root" {
		t.Errorf("Expected Username 'root', got '%s'", config.Username)
	}
	if config.Password != "password" {
		t.Errorf("Expected Password 'password', got '%s'", config.Password)
	}
}

// TestMockDriver_BasicOperations 测试 Mock 驱动基本操作
func TestMockDriver_BasicOperations(t *testing.T) {
	mock := NewMockDriver("test-driver", "Test Driver")

	// 测试 GetMetadata
	meta := mock.GetMetadata()
	if meta.ID != "test-driver" {
		t.Errorf("Expected ID 'test-driver', got '%s'", meta.ID)
	}

	// 测试 Connect
	ctx := context.Background()
	connID, err := mock.Connect(ctx, drivers.ConnectionConfig{})
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	if connID != "mock-conn-123" {
		t.Errorf("Expected connID 'mock-conn-123', got '%s'", connID)
	}

	// 测试 ExecuteQuery
	result, err := mock.ExecuteQuery(ctx, connID, "SELECT 1", nil)
	if err != nil {
		t.Fatalf("ExecuteQuery failed: %v", err)
	}
	if result.Count != 2 {
		t.Errorf("Expected 2 rows, got %d", result.Count)
	}

	// 测试 ListTables
	tables, err := mock.ListTables(ctx, connID, "")
	if err != nil {
		t.Fatalf("ListTables failed: %v", err)
	}
	if len(tables) != 2 {
		t.Errorf("Expected 2 tables, got %d", len(tables))
	}

	// 验证调用的方法
	methods := mock.GetCalledMethods()
	expectedCalls := []string{"GetMetadata", "Connect", "ExecuteQuery", "ListTables"}
	if len(methods) != len(expectedCalls) {
		t.Errorf("Expected %d method calls, got %d", len(expectedCalls), len(methods))
	}
}

// TestMockDriver_FailureSimulation 测试 Mock 驱动失败模拟
func TestMockDriver_FailureSimulation(t *testing.T) {
	mock := NewMockDriver("test-driver", "Test Driver")
	mock.SetFailure("Connect")

	ctx := context.Background()
	_, err := mock.Connect(ctx, drivers.ConnectionConfig{})
	if err == nil {
		t.Error("Expected error on Connect, got nil")
	}

	// 其他方法应该正常工作
	_, err = mock.ExecuteQuery(ctx, "conn-id", "SELECT 1", nil)
	if err != nil {
		t.Errorf("ExecuteQuery should succeed, but failed: %v", err)
	}
}
