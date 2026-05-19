// Package connectorsvc provides native Go database driver support and JDBC bridge
package connectorsvc

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/rdatastation/rdata-sidecar/internal/common"
	gaussdb_native "github.com/rdatastation/rdata-sidecar/internal/connectors/gaussdb/go_native"
	mysql_native "github.com/rdatastation/rdata-sidecar/internal/connectors/mysql/go_native"
	mysql_jdbc "github.com/rdatastation/rdata-sidecar/internal/connectors/mysql/jdbc"
	oceanbase_native "github.com/rdatastation/rdata-sidecar/internal/connectors/oceanbase/go_native"
	postgres_native "github.com/rdatastation/rdata-sidecar/internal/connectors/native/postgres"
	sqlite_native "github.com/rdatastation/rdata-sidecar/internal/connectors/native/sqlite"
	mssql_native "github.com/rdatastation/rdata-sidecar/internal/connectors/native/mssql"
	oracle_native "github.com/rdatastation/rdata-sidecar/internal/connectors/native/oracle"
	"github.com/rdatastation/rdata-sidecar/internal/drivers"
)

const componentName = "connectors"

// Service implements the connectors service
type Service struct {
	logger  *slog.Logger
	manager *drivers.DriverManager
}

// NewService creates a new connectors service instance
func NewService(logger *slog.Logger) *Service {
	s := &Service{
		logger:  logger.With(common.FieldComponent, componentName),
		manager: drivers.NewDriverManager(),
	}

	s.registerBuiltinDrivers()
	return s
}

// registerBuiltinDrivers 注册所有内置驱动
func (s *Service) registerBuiltinDrivers() {
	// MySQL Native Driver
	mysqlNative := mysql_native.NewMySQLDriver()
	if err := s.manager.Register(mysqlNative); err != nil {
		s.logger.Warn("failed to register MySQL native driver", "error", err)
	} else {
		s.logger.Info("MySQL native driver registered")
	}

	// MySQL JDBC Bridge Driver
	mysqlJDBC := mysql_jdbc.NewMySQLJDBCDriver()
	if err := s.manager.Register(mysqlJDBC); err != nil {
		s.logger.Warn("failed to register MySQL JDBC driver", "error", err)
	} else {
		s.logger.Info("MySQL JDBC bridge driver registered")
	}

	// OceanBase Native Driver (国产数据库)
	oceanbaseNative := oceanbase_native.NewOceanBaseDriver()
	if err := s.manager.Register(oceanbaseNative); err != nil {
		s.logger.Warn("failed to register OceanBase native driver", "error", err)
	} else {
		s.logger.Info("OceanBase native driver registered")
	}

	// GaussDB Native Driver (国产数据库 - 华为)
	gaussdbNative := gaussdb_native.NewGaussDBDriver()
	if err := s.manager.Register(gaussdbNative); err != nil {
		s.logger.Warn("failed to register GaussDB native driver", "error", err)
	} else {
		s.logger.Info("GaussDB native driver registered")
	}

	// PostgreSQL Native Driver
	postgresNative := postgres_native.NewPostgreSQLDriver()
	if err := s.manager.Register(postgresNative); err != nil {
		s.logger.Warn("failed to register PostgreSQL native driver", "error", err)
	} else {
		s.logger.Info("PostgreSQL native driver registered")
	}

	// SQLite Native Driver
	sqliteNative := sqlite_native.NewSQLiteDriver()
	if err := s.manager.Register(sqliteNative); err != nil {
		s.logger.Warn("failed to register SQLite native driver", "error", err)
	} else {
		s.logger.Info("SQLite native driver registered")
	}

	// SQL Server Native Driver
	mssqlNative := mssql_native.NewMSSQLDriver()
	if err := s.manager.Register(mssqlNative); err != nil {
		s.logger.Warn("failed to register SQL Server native driver", "error", err)
	} else {
		s.logger.Info("SQL Server native driver registered")
	}

	// Oracle Native Driver
	oracleNative := oracle_native.NewOracleDriver()
	if err := s.manager.Register(oracleNative); err != nil {
		s.logger.Warn("failed to register Oracle native driver", "error", err)
	} else {
		s.logger.Info("Oracle native driver registered")
	}
}

// Name returns the service name
func (s *Service) Name() string {
	return componentName
}

// Start initializes the connectors service
func (s *Service) Start() error {
	s.logger.Info("Connectors service starting", "driver_count", s.manager.DriverCount())
	return nil
}

// Stop gracefully shuts down the connectors service
func (s *Service) Stop() error {
	s.logger.Info("Connectors service stopping")
	return nil
}

// RegisterRoutes registers all connectors RPC handlers
func (s *Service) RegisterRoutes(register func(method string, handler common.HandlerFunc)) {
	register("connectors.list_available", s.handleListAvailable)
	register("connectors.test_connection", s.handleTestConnection)
	register("connectors.execute_query", s.handleExecuteQuery)
	register("connectors.list_tables", s.handleListTables)
}

// ConnectionParams represents database connection parameters
type ConnectionParams struct {
	DriverID string `json:"driver_id"`
	DSN      string `json:"dsn,omitempty"`
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
	Database string `json:"database,omitempty"`
	Host     string `json:"host,omitempty"`
	Port     int    `json:"port,omitempty"`
}

// QueryParams represents query execution parameters
type QueryParams struct {
	Connection ConnectionParams `json:"connection"`
	SQL        string           `json:"sql"`
	Params     []interface{}    `json:"params,omitempty"`
}

// handleListAvailable handles the connectors.list_available RPC method
func (s *Service) handleListAvailable(ctx context.Context, params json.RawMessage) (interface{}, error) {
	s.logger.Debug("listing available connectors")
	drivers := s.manager.ListDrivers()
	return map[string]interface{}{
		"drivers": drivers,
		"count":   len(drivers),
	}, nil
}

// handleTestConnection handles the connectors.test_connection RPC method
func (s *Service) handleTestConnection(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var connParams ConnectionParams
	if err := json.Unmarshal(params, &connParams); err != nil {
		return nil, common.NewSidecarError(common.InvalidRequest, "invalid connection parameters", err.Error())
	}

	if connParams.DriverID == "" {
		return nil, common.NewSidecarError(common.InvalidRequest, "driver_id is required", nil)
	}

	driver, err := s.manager.GetDriver(connParams.DriverID)
	if err != nil {
		return nil, common.NewSidecarError(common.ConnectorNotFoundError, "driver not found", err.Error())
	}

	config := s.buildConnectionConfig(connParams)
	err = driver.TestConnection(ctx, config)
	if err != nil {
		return map[string]interface{}{"success": false, "error": err.Error()}, nil
	}

	return map[string]interface{}{"success": true}, nil
}

// handleExecuteQuery handles the connectors.execute_query RPC method
func (s *Service) handleExecuteQuery(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var queryParams QueryParams
	if err := json.Unmarshal(params, &queryParams); err != nil {
		return nil, common.NewSidecarError(common.InvalidRequest, "invalid query parameters", err.Error())
	}

	if queryParams.Connection.DriverID == "" {
		return nil, common.NewSidecarError(common.InvalidRequest, "driver_id is required", nil)
	}
	if queryParams.SQL == "" {
		return nil, common.NewSidecarError(common.InvalidRequest, "sql is required", nil)
	}

	driver, err := s.manager.GetDriver(queryParams.Connection.DriverID)
	if err != nil {
		return nil, common.NewSidecarError(common.ConnectorNotFoundError, "driver not found", err.Error())
	}

	config := s.buildConnectionConfig(queryParams.Connection)
	connID, err := driver.Connect(ctx, config)
	if err != nil {
		return nil, common.NewSidecarError(common.ConnectorConnectionError, "failed to connect", err.Error())
	}
	defer driver.Disconnect(ctx, connID)

	result, err := driver.ExecuteQuery(ctx, connID, queryParams.SQL, queryParams.Params)
	if err != nil {
		return nil, common.NewSidecarError(common.ConnectorQueryError, "query execution failed", err.Error())
	}

	return result, nil
}

// handleListTables handles the connectors.list_tables RPC method
func (s *Service) handleListTables(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var connParams ConnectionParams
	if err := json.Unmarshal(params, &connParams); err != nil {
		return nil, common.NewSidecarError(common.InvalidRequest, "invalid connection parameters", err.Error())
	}

	if connParams.DriverID == "" {
		return nil, common.NewSidecarError(common.InvalidRequest, "driver_id is required", nil)
	}

	driver, err := s.manager.GetDriver(connParams.DriverID)
	if err != nil {
		return nil, common.NewSidecarError(common.ConnectorNotFoundError, "driver not found", err.Error())
	}

	config := s.buildConnectionConfig(connParams)
	connID, err := driver.Connect(ctx, config)
	if err != nil {
		return nil, common.NewSidecarError(common.ConnectorConnectionError, "failed to connect", err.Error())
	}
	defer driver.Disconnect(ctx, connID)

	tables, err := driver.ListTables(ctx, connID, "")
	if err != nil {
		return nil, common.NewSidecarError(common.ConnectorQueryError, "failed to list tables", err.Error())
	}

	return map[string]interface{}{"tables": tables, "count": len(tables)}, nil
}

// buildConnectionConfig builds ConnectionConfig from ConnectionParams
func (s *Service) buildConnectionConfig(params ConnectionParams) drivers.ConnectionConfig {
	return drivers.ConnectionConfig{
		DriverID: params.DriverID,
		Host:     params.Host,
		Port:     params.Port,
		Database: params.Database,
		Username: params.Username,
		Password: params.Password,
		DSN:      params.DSN,
	}
}
