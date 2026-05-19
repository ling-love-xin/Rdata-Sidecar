package drivers

import (
	"context"
	"fmt"
	"sync"
)

// DatabaseDriver 所有驱动必须实现的接口（类似 Rust trait）
type DatabaseDriver interface {
	// GetMetadata 返回驱动元数据
	GetMetadata() DriverMetadata

	// Connect 建立数据库连接，返回连接 ID
	Connect(ctx context.Context, config ConnectionConfig) (string, error)

	// Disconnect 断开连接
	Disconnect(ctx context.Context, connectionID string) error

	// ExecuteQuery 执行查询
	ExecuteQuery(ctx context.Context, connectionID string, sql string, params []interface{}) (*QueryResult, error)

	// ExecuteUpdate 执行更新/插入/删除
	ExecuteUpdate(ctx context.Context, connectionID string, sql string, params []interface{}) (int64, error)

	// ListTables 列出所有表
	ListTables(ctx context.Context, connectionID string, schema string) ([]TableInfo, error)

	// GetTableSchema 获取表结构
	GetTableSchema(ctx context.Context, connectionID string, tableName string, schema string) ([]ColumnMeta, error)

	// TestConnection 测试连接（不建立持久连接）
	TestConnection(ctx context.Context, config ConnectionConfig) error

	// Close 关闭驱动资源
	Close() error
}

// DriverManager 驱动管理器
type DriverManager struct {
	drivers map[string]DatabaseDriver
	mu      sync.RWMutex
}

// NewDriverManager 创建新的驱动管理器
func NewDriverManager() *DriverManager {
	return &DriverManager{
		drivers: make(map[string]DatabaseDriver),
	}
}

// Register 注册一个驱动
func (dm *DriverManager) Register(driver DatabaseDriver) error {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	metadata := driver.GetMetadata()
	if _, exists := dm.drivers[metadata.ID]; exists {
		return fmt.Errorf("driver with ID '%s' already registered", metadata.ID)
	}

	dm.drivers[metadata.ID] = driver
	return nil
}

// GetDriver 根据 ID 获取驱动
func (dm *DriverManager) GetDriver(driverID string) (DatabaseDriver, error) {
	dm.mu.RLock()
	defer dm.mu.RUnlock()

	driver, exists := dm.drivers[driverID]
	if !exists {
		return nil, fmt.Errorf("driver '%s' not found", driverID)
	}

	return driver, nil
}

// ListDrivers 列出所有已注册的驱动元数据
func (dm *DriverManager) ListDrivers() []DriverMetadata {
	dm.mu.RLock()
	defer dm.mu.RUnlock()

	metadatas := make([]DriverMetadata, 0, len(dm.drivers))
	for _, driver := range dm.drivers {
		metadatas = append(metadatas, driver.GetMetadata())
	}

	return metadatas
}

// GetDriverByDBType 根据数据库类型和驱动类型获取驱动列表
func (dm *DriverManager) GetDriverByDBType(dbType DatabaseType, driverType DriverType) []DriverMetadata {
	dm.mu.RLock()
	defer dm.mu.RUnlock()

	var result []DriverMetadata
	for _, driver := range dm.drivers {
		metadata := driver.GetMetadata()
		if metadata.DBType == dbType && metadata.DriverType == driverType {
			result = append(result, metadata)
		}
	}

	return result
}

// HasDriver 检查是否已注册指定 ID 的驱动
func (dm *DriverManager) HasDriver(driverID string) bool {
	dm.mu.RLock()
	defer dm.mu.RUnlock()

	_, exists := dm.drivers[driverID]
	return exists
}

// DriverCount 获取已注册的驱动数量
func (dm *DriverManager) DriverCount() int {
	dm.mu.RLock()
	defer dm.mu.RUnlock()

	return len(dm.drivers)
}

// Clear 清空所有注册的驱动（主要用于测试）
func (dm *DriverManager) Clear() {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	dm.drivers = make(map[string]DatabaseDriver)
}
