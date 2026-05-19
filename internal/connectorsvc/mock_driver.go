package connectorsvc

import (
	"context"
	"fmt"

	"github.com/rdatastation/rdata-sidecar/internal/drivers"
)

// MockDriver 模拟数据库驱动，用于单元测试
type MockDriver struct {
	metadata      drivers.DriverMetadata
	shouldFail    bool
	failOnMethod  string
	mockConnID    string
	mockResult    *drivers.QueryResult
	mockTables    []drivers.TableInfo
	mockSchema    []drivers.ColumnMeta
	calledMethods []string
}

// NewMockDriver 创建新的 Mock 驱动
func NewMockDriver(id string, name string) *MockDriver {
	return &MockDriver{
		metadata: drivers.DriverMetadata{
			ID:           id,
			Name:         name,
			DBType:       drivers.DBTypeMySQL,
			DriverType:   drivers.DriverTypeNative,
			Version:      "1.0.0",
			Priority:     100,
			IsBuiltin:    false,
			Capabilities: []string{"query", "metadata"},
		},
		mockConnID: "mock-conn-123",
		mockResult: &drivers.QueryResult{
			Columns: []drivers.ColumnMeta{
				{Name: "id", Type: "INT", Nullable: false},
				{Name: "name", Type: "VARCHAR", Nullable: true},
			},
			Rows: [][]interface{}{
				{1, "Alice"},
				{2, "Bob"},
			},
			Count: 2,
		},
		mockTables: []drivers.TableInfo{
			{Name: "users", Schema: "public"},
			{Name: "orders", Schema: "public"},
		},
		mockSchema: []drivers.ColumnMeta{
			{Name: "id", Type: "INT", Nullable: false},
			{Name: "name", Type: "VARCHAR(100)", Nullable: true},
		},
	}
}

// SetFailure 设置驱动在指定方法上失败
func (m *MockDriver) SetFailure(method string) {
	m.shouldFail = true
	m.failOnMethod = method
}

// GetCalledMethods 获取已调用的方法列表
func (m *MockDriver) GetCalledMethods() []string {
	return m.calledMethods
}

// recordCall 记录方法调用
func (m *MockDriver) recordCall(method string) {
	m.calledMethods = append(m.calledMethods, method)
}

// shouldFailOn 检查是否应该在当前方法上失败
func (m *MockDriver) shouldFailOn(method string) error {
	if m.shouldFail && m.failOnMethod == method {
		return fmt.Errorf("mock error on %s", method)
	}
	return nil
}

// GetMetadata 返回驱动元数据
func (m *MockDriver) GetMetadata() drivers.DriverMetadata {
	m.recordCall("GetMetadata")
	return m.metadata
}

// Connect 建立数据库连接（模拟）
func (m *MockDriver) Connect(ctx context.Context, config drivers.ConnectionConfig) (string, error) {
	m.recordCall("Connect")
	if err := m.shouldFailOn("Connect"); err != nil {
		return "", err
	}
	return m.mockConnID, nil
}

// Disconnect 断开连接（模拟）
func (m *MockDriver) Disconnect(ctx context.Context, connectionID string) error {
	m.recordCall("Disconnect")
	if err := m.shouldFailOn("Disconnect"); err != nil {
		return err
	}
	return nil
}

// ExecuteQuery 执行查询（模拟）
func (m *MockDriver) ExecuteQuery(ctx context.Context, connectionID string, sql string, params []interface{}) (*drivers.QueryResult, error) {
	m.recordCall("ExecuteQuery")
	if err := m.shouldFailOn("ExecuteQuery"); err != nil {
		return nil, err
	}
	return m.mockResult, nil
}

// ExecuteUpdate 执行更新（模拟）
func (m *MockDriver) ExecuteUpdate(ctx context.Context, connectionID string, sql string, params []interface{}) (int64, error) {
	m.recordCall("ExecuteUpdate")
	if err := m.shouldFailOn("ExecuteUpdate"); err != nil {
		return 0, err
	}
	return 1, nil
}

// ListTables 列出表（模拟）
func (m *MockDriver) ListTables(ctx context.Context, connectionID string, schema string) ([]drivers.TableInfo, error) {
	m.recordCall("ListTables")
	if err := m.shouldFailOn("ListTables"); err != nil {
		return nil, err
	}
	return m.mockTables, nil
}

// GetTableSchema 获取表结构（模拟）
func (m *MockDriver) GetTableSchema(ctx context.Context, connectionID string, tableName string, schema string) ([]drivers.ColumnMeta, error) {
	m.recordCall("GetTableSchema")
	if err := m.shouldFailOn("GetTableSchema"); err != nil {
		return nil, err
	}
	return m.mockSchema, nil
}

// TestConnection 测试连接（模拟）
func (m *MockDriver) TestConnection(ctx context.Context, config drivers.ConnectionConfig) error {
	m.recordCall("TestConnection")
	if err := m.shouldFailOn("TestConnection"); err != nil {
		return err
	}
	return nil
}

// Close 关闭驱动
func (m *MockDriver) Close() error {
	m.recordCall("Close")
	return nil
}
