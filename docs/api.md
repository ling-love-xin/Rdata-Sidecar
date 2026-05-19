# Rdata-Sidecar API 文档

## 概述

Rdata-Sidecar 通过 JSON-RPC 2.0 over HTTP 提供数据库连接和查询能力。所有 RPC 请求发送到 `http://localhost:{port}/rpc`，使用 POST 方法。

---

## Connectors 服务 API

Connectors 服务提供原生 Go 数据库驱动的连接和查询功能。

### connectors.list_available

列出所有可用的原生数据库驱动。

**请求参数**：无

**响应格式**：

```json
{
  "jsonrpc": "2.0",
  "result": {
    "drivers": [
      {
        "id": "mysql-native",
        "name": "MySQL (Go Native)",
        "db_type": "mysql",
        "driver_type": "native",
        "version": "1.7.1",
        "priority": 100,
        "is_builtin": true,
        "capabilities": ["query", "metadata", "batch", "transactions"],
        "driver_config": {
          "default_port": 3306,
          "supports_ssl": true,
          "charset": "utf8mb4"
        }
      }
    ],
    "count": 1
  },
  "id": 1
}
```

---

### connectors.test_connection

测试数据库连接是否可用。

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| driver_id | string | 是 | 驱动 ID，如 "mysql-native" |
| host | string | 否 | 数据库主机地址，默认 localhost |
| port | int | 否 | 数据库端口 |
| database | string | 否 | 数据库名称 |
| username | string | 否 | 用户名 |
| password | string | 否 | 密码 |
| dsn | string | 否 | 完整连接字符串（优先使用） |

**请求示例**：

```json
{
  "jsonrpc": "2.0",
  "method": "connectors.test_connection",
  "params": {
    "driver_id": "mysql-native",
    "host": "localhost",
    "port": 3306,
    "database": "testdb",
    "username": "root",
    "password": "secret"
  },
  "id": 1
}
```

**响应格式**：

```json
{
  "jsonrpc": "2.0",
  "result": {
    "success": true
  },
  "id": 1
}
```

失败响应：

```json
{
  "jsonrpc": "2.0",
  "result": {
    "success": false,
    "error": "Access denied for user 'root'@'localhost'"
  },
  "id": 1
}
```

---

### connectors.execute_query

执行 SQL 查询并返回结果集。

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| connection | object | 是 | 连接配置（同 test_connection 参数） |
| sql | string | 是 | SQL 查询语句 |
| params | array | 否 | 参数化查询的参数列表 |

**请求示例**：

```json
{
  "jsonrpc": "2.0",
  "method": "connectors.execute_query",
  "params": {
    "connection": {
      "driver_id": "mysql-native",
      "host": "localhost",
      "port": 3306,
      "database": "testdb",
      "username": "root",
      "password": "secret"
    },
    "sql": "SELECT id, name, email FROM users WHERE age > ?",
    "params": [18]
  },
  "id": 2
}
```

**响应格式**：

```json
{
  "jsonrpc": "2.0",
  "result": {
    "columns": [
      {"name": "id", "type": "INT", "nullable": false},
      {"name": "name", "type": "VARCHAR", "nullable": true},
      {"name": "email", "type": "VARCHAR", "nullable": true}
    ],
    "rows": [
      [1, "Alice", "alice@example.com"],
      [2, "Bob", "bob@example.com"]
    ],
    "count": 2
  },
  "id": 2
}
```

**列类型映射**：

| 数据库类型 | JSON 类型 | 说明 |
|------------|-----------|------|
| INT, BIGINT | number | 整数类型 |
| FLOAT, DOUBLE | number | 浮点数 |
| VARCHAR, TEXT | string | 文本类型 |
| DATETIME, TIMESTAMP | string | ISO8601 格式 |
| BLOB, BINARY | object | `{type: "binary", data: "base64..."}` |
| NULL | null | 空值 |

---

### connectors.list_tables

列出数据库中的所有表。

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| driver_id | string | 是 | 驱动 ID |
| host | string | 否 | 数据库主机 |
| port | int | 否 | 数据库端口 |
| database | string | 否 | 数据库名称 |
| username | string | 否 | 用户名 |
| password | string | 否 | 密码 |

**请求示例**：

```json
{
  "jsonrpc": "2.0",
  "method": "connectors.list_tables",
  "params": {
    "driver_id": "mysql-native",
    "host": "localhost",
    "port": 3306,
    "database": "testdb",
    "username": "root",
    "password": "secret"
  },
  "id": 3
}
```

**响应格式**：

```json
{
  "jsonrpc": "2.0",
  "result": {
    "tables": [
      {"name": "users", "schema": "testdb"},
      {"name": "orders", "schema": "testdb"},
      {"name": "products", "schema": "testdb"}
    ],
    "count": 3
  },
  "id": 3
}
```

---

## JDBC 服务 API

JDBC 服务通过 Java 桥接提供 JDBC 驱动的连接和查询功能。

### jdbc.test_connection

测试 JDBC 数据库连接。

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| driver_class | string | 是 | JDBC 驱动类名 |
| url | string | 是 | JDBC URL |
| username | string | 否 | 用户名 |
| password | string | 否 | 密码 |

**请求示例**：

```json
{
  "jsonrpc": "2.0",
  "method": "jdbc.test_connection",
  "params": {
    "driver_class": "oracle.jdbc.OracleDriver",
    "url": "jdbc:oracle:thin:@localhost:1521:ORCL",
    "username": "scott",
    "password": "tiger"
  },
  "id": 1
}
```

**响应格式**：同 `connectors.test_connection`

---

### jdbc.execute_query

执行 JDBC SQL 查询。

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| driver_class | string | 是 | JDBC 驱动类名 |
| url | string | 是 | JDBC URL |
| username | string | 否 | 用户名 |
| password | string | 否 | 密码 |
| sql | string | 是 | SQL 查询语句 |
| params | array | 否 | 参数化查询参数 |

**请求示例**：

```json
{
  "jsonrpc": "2.0",
  "method": "jdbc.execute_query",
  "params": {
    "driver_class": "oracle.jdbc.OracleDriver",
    "url": "jdbc:oracle:thin:@localhost:1521:ORCL",
    "username": "scott",
    "password": "tiger",
    "sql": "SELECT * FROM employees WHERE department_id = ?",
    "params": [10]
  },
  "id": 2
}
```

**响应格式**：同 `connectors.execute_query`

---

### jdbc.list_tables

列出 JDBC 数据库中的所有表。

**请求参数**：同 `jdbc.test_connection`

**响应格式**：同 `connectors.list_tables`

---

### jdbc.get_table_schema

获取表的列结构信息。

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| driver_class | string | 是 | JDBC 驱动类名 |
| url | string | 是 | JDBC URL |
| username | string | 否 | 用户名 |
| password | string | 否 | 密码 |
| table_name | string | 是 | 表名 |
| schema | string | 否 | Schema 名称 |

**请求示例**：

```json
{
  "jsonrpc": "2.0",
  "method": "jdbc.get_table_schema",
  "params": {
    "driver_class": "oracle.jdbc.OracleDriver",
    "url": "jdbc:oracle:thin:@localhost:1521:ORCL",
    "username": "scott",
    "password": "tiger",
    "table_name": "employees",
    "schema": "HR"
  },
  "id": 3
}
```

**响应格式**：

```json
{
  "jsonrpc": "2.0",
  "result": {
    "columns": [
      {"name": "EMPLOYEE_ID", "type": "NUMBER", "nullable": false},
      {"name": "FIRST_NAME", "type": "VARCHAR2", "nullable": true},
      {"name": "LAST_NAME", "type": "VARCHAR2", "nullable": false},
      {"name": "HIRE_DATE", "type": "DATE", "nullable": false}
    ]
  },
  "id": 3
}
```

---

## 错误处理

### 标准 JSON-RPC 错误码

| 错误码 | 含义 |
|--------|------|
| -32700 | Parse Error - JSON 解析错误 |
| -32600 | Invalid Request - 无效请求 |
| -32601 | Method Not Found - 方法未找到 |
| -32602 | Invalid Params - 无效参数 |
| -32603 | Internal Error - 内部错误 |

### 业务错误码

#### JDBC 模块 (-32000 ~ -32019)

| 错误码 | 含义 |
|--------|------|
| -32000 | JDBC Connection Error - 连接失败 |
| -32001 | JDBC Query Error - 查询失败 |
| -32002 | JDBC Initialization Error - 初始化失败 |

#### LSP 模块 (-32020 ~ -32039)

| 错误码 | 含义 |
|--------|------|
| -32020 | LSP Format Error - 格式化失败 |
| -32021 | LSP Parse Error - 解析失败 |
| -32022 | LSP Completion Error - 代码补全失败 |

#### Connectors 模块 (-32040 ~ -32059)

| 错误码 | 含义 |
|--------|------|
| -32040 | Connector Not Found - 驱动未找到 |
| -32041 | Connector Connection Error - 连接失败 |
| -32042 | Connector Query Error - 查询失败 |

### 错误响应示例

```json
{
  "jsonrpc": "2.0",
  "error": {
    "code": -32041,
    "message": "Connection failed",
    "data": "Access denied for user 'root'@'localhost' (using password: YES)"
  },
  "id": 1
}
```

---

## 使用示例

### cURL 示例

#### 测试 MySQL 连接

```bash
curl -X POST http://localhost:12345/rpc \
  -H "Content-Type: application/json" \
  -d '{
    "jsonrpc": "2.0",
    "method": "connectors.test_connection",
    "params": {
      "driver_id": "mysql-native",
      "host": "localhost",
      "port": 3306,
      "database": "testdb",
      "username": "root",
      "password": "secret"
    },
    "id": 1
  }'
```

#### 执行查询

```bash
curl -X POST http://localhost:12345/rpc \
  -H "Content-Type: application/json" \
  -d '{
    "jsonrpc": "2.0",
    "method": "connectors.execute_query",
    "params": {
      "connection": {
        "driver_id": "mysql-native",
        "host": "localhost",
        "port": 3306,
        "database": "testdb",
        "username": "root",
        "password": "secret"
      },
      "sql": "SELECT * FROM users LIMIT 10",
      "params": []
    },
    "id": 2
  }'
```

### JavaScript 示例

```javascript
async function testConnection() {
  const response = await fetch('http://localhost:12345/rpc', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({
      jsonrpc: '2.0',
      method: 'connectors.test_connection',
      params: {
        driver_id: 'mysql-native',
        host: 'localhost',
        port: 3306,
        database: 'testdb',
        username: 'root',
        password: 'secret',
      },
      id: 1,
    }),
  });

  const result = await response.json();
  console.log(result);
}

async function executeQuery(sql, params = []) {
  const response = await fetch('http://localhost:12345/rpc', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({
      jsonrpc: '2.0',
      method: 'connectors.execute_query',
      params: {
        connection: {
          driver_id: 'mysql-native',
          host: 'localhost',
          port: 3306,
          database: 'testdb',
          username: 'root',
          password: 'secret',
        },
        sql: sql,
        params: params,
      },
      id: 2,
    }),
  });

  const result = await response.json();
  return result.result;
}

// 使用示例
testConnection();
executeQuery('SELECT * FROM users WHERE age > ?', [18])
  .then(data => {
    console.log('Columns:', data.columns);
    console.log('Rows:', data.rows);
    console.log('Count:', data.count);
  });
```

### Python 示例

```python
import requests
import json

SIDECAR_URL = "http://localhost:12345/rpc"

def test_connection():
    payload = {
        "jsonrpc": "2.0",
        "method": "connectors.test_connection",
        "params": {
            "driver_id": "mysql-native",
            "host": "localhost",
            "port": 3306,
            "database": "testdb",
            "username": "root",
            "password": "secret"
        },
        "id": 1
    }
    
    response = requests.post(SIDECAR_URL, json=payload)
    return response.json()

def execute_query(sql, params=None):
    payload = {
        "jsonrpc": "2.0",
        "method": "connectors.execute_query",
        "params": {
            "connection": {
                "driver_id": "mysql-native",
                "host": "localhost",
                "port": 3306,
                "database": "testdb",
                "username": "root",
                "password": "secret"
            },
            "sql": sql,
            "params": params or []
        },
        "id": 2
    }
    
    response = requests.post(SIDECAR_URL, json=payload)
    return response.json()["result"]

# 使用示例
result = test_connection()
print("Connection test:", result)

data = execute_query("SELECT * FROM users WHERE age > ?", [18])
print("Columns:", data["columns"])
print("Rows:", data["rows"])
print("Count:", data["count"])
```

---

## 最佳实践

### 1. 连接管理

- 对于频繁查询的场景，建议在应用层维护连接池
- 每次查询后及时断开连接，避免资源泄漏
- 使用参数化查询防止 SQL 注入

### 2. 错误处理

- 始终检查响应的 `error` 字段
- 根据错误码进行不同的错误处理策略
- 记录详细的错误日志用于排查问题

### 3. 性能优化

- 对于大批量数据，考虑分页查询
- 使用合适的连接池配置
- 避免在单个查询中返回过多列或行

### 4. 安全建议

- 不要在日志中输出明文密码
- 使用环境变量或密钥管理系统存储敏感信息
- 启用数据库的 SSL/TLS 加密连接
