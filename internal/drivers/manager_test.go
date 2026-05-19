package drivers

import (
	"context"
	"testing"
)

// MockDriver 用于测试的模拟驱动
type MockDriver struct {
	metadata DriverMetadata
}

func NewMockDriver(id string, name string, dbType DatabaseType) *MockDriver {
	return &MockDriver{
		metadata: DriverMetadata{
			ID:         id,
			Name:       name,
			DBType:     dbType,
			DriverType: DriverTypeNative,
			Version:    "1.0.0",
			Priority:   100,
			IsBuiltin:  true,
		},
	}
}

func (m *MockDriver) GetMetadata() DriverMetadata {
	return m.metadata
}

func (m *MockDriver) Connect(ctx context.Context, config ConnectionConfig) (string, error) {
	return "mock-conn-123", nil
}

func (m *MockDriver) Disconnect(ctx context.Context, connectionID string) error {
	return nil
}

func (m *MockDriver) ExecuteQuery(ctx context.Context, connectionID string, sql string, params []interface{}) (*QueryResult, error) {
	return &QueryResult{
		Columns: []ColumnMeta{{Name: "id", Type: "INT"}},
		Rows:    [][]interface{}{{1}},
		Count:   1,
	}, nil
}

func (m *MockDriver) ExecuteUpdate(ctx context.Context, connectionID string, sql string, params []interface{}) (int64, error) {
	return 1, nil
}

func (m *MockDriver) ListTables(ctx context.Context, connectionID string, schema string) ([]TableInfo, error) {
	return []TableInfo{}, nil
}

func (m *MockDriver) GetTableSchema(ctx context.Context, connectionID string, tableName string, schema string) ([]ColumnMeta, error) {
	return []ColumnMeta{}, nil
}

func (m *MockDriver) TestConnection(ctx context.Context, config ConnectionConfig) error {
	return nil
}

func (m *MockDriver) Close() error {
	return nil
}

// TestDriverManager_Register 测试驱动注册
func TestDriverManager_Register(t *testing.T) {
	dm := NewDriverManager()

	// 注册第一个驱动
	driver1 := NewMockDriver("test-driver-1", "Test Driver 1", DBTypeMySQL)
	err := dm.Register(driver1)
	if err != nil {
		t.Fatalf("failed to register driver: %v", err)
	}

	// 验证驱动已注册
	if dm.DriverCount() != 1 {
		t.Errorf("expected 1 driver, got %d", dm.DriverCount())
	}

	// 尝试注册相同 ID 的驱动（应该失败）
	driver2 := NewMockDriver("test-driver-1", "Duplicate Driver", DBTypePostgreSQL)
	err = dm.Register(driver2)
	if err == nil {
		t.Error("expected error when registering duplicate driver, got nil")
	}
}

// TestDriverManager_GetDriver 测试获取驱动
func TestDriverManager_GetDriver(t *testing.T) {
	dm := NewDriverManager()

	// 注册驱动
	driver := NewMockDriver("mysql-test", "MySQL Test", DBTypeMySQL)
	dm.Register(driver)

	// 获取存在的驱动
	retrieved, err := dm.GetDriver("mysql-test")
	if err != nil {
		t.Fatalf("failed to get driver: %v", err)
	}

	if retrieved.GetMetadata().Name != "MySQL Test" {
		t.Errorf("expected 'MySQL Test', got '%s'", retrieved.GetMetadata().Name)
	}

	// 获取不存在的驱动
	_, err = dm.GetDriver("nonexistent")
	if err == nil {
		t.Error("expected error when getting nonexistent driver, got nil")
	}
}

// TestDriverManager_ListDrivers 测试列出驱动
func TestDriverManager_ListDrivers(t *testing.T) {
	dm := NewDriverManager()

	// 注册多个驱动
	dm.Register(NewMockDriver("driver-1", "Driver 1", DBTypeMySQL))
	dm.Register(NewMockDriver("driver-2", "Driver 2", DBTypePostgreSQL))
	dm.Register(NewMockDriver("driver-3", "Driver 3", DBTypeSQLite))

	// 列出所有驱动
	drivers := dm.ListDrivers()
	if len(drivers) != 3 {
		t.Errorf("expected 3 drivers, got %d", len(drivers))
	}
}

// TestDriverManager_GetDriverByDBType 测试按数据库类型获取驱动
func TestDriverManager_GetDriverByDBType(t *testing.T) {
	dm := NewDriverManager()

	// 注册不同类型的驱动
	dm.Register(NewMockDriver("mysql-1", "MySQL 1", DBTypeMySQL))
	dm.Register(NewMockDriver("mysql-2", "MySQL 2", DBTypeMySQL))
	dm.Register(NewMockDriver("postgres-1", "PostgreSQL 1", DBTypePostgreSQL))

	// 获取 MySQL 驱动
	mysqlDrivers := dm.GetDriverByDBType(DBTypeMySQL, DriverTypeNative)
	if len(mysqlDrivers) != 2 {
		t.Errorf("expected 2 MySQL drivers, got %d", len(mysqlDrivers))
	}

	// 获取 PostgreSQL 驱动
	pgDrivers := dm.GetDriverByDBType(DBTypePostgreSQL, DriverTypeNative)
	if len(pgDrivers) != 1 {
		t.Errorf("expected 1 PostgreSQL driver, got %d", len(pgDrivers))
	}
}

// TestDriverManager_HasDriver 测试检查驱动是否存在
func TestDriverManager_HasDriver(t *testing.T) {
	dm := NewDriverManager()

	dm.Register(NewMockDriver("test-driver", "Test Driver", DBTypeMySQL))

	if !dm.HasDriver("test-driver") {
		t.Error("expected driver to exist")
	}

	if dm.HasDriver("nonexistent") {
		t.Error("expected driver to not exist")
	}
}

// TestDriverManager_Clear 测试清空驱动
func TestDriverManager_Clear(t *testing.T) {
	dm := NewDriverManager()

	dm.Register(NewMockDriver("driver-1", "Driver 1", DBTypeMySQL))
	dm.Register(NewMockDriver("driver-2", "Driver 2", DBTypePostgreSQL))

	if dm.DriverCount() != 2 {
		t.Errorf("expected 2 drivers before clear, got %d", dm.DriverCount())
	}

	dm.Clear()

	if dm.DriverCount() != 0 {
		t.Errorf("expected 0 drivers after clear, got %d", dm.DriverCount())
	}
}
