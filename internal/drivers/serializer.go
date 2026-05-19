package drivers

import (
	"database/sql"
	"encoding/base64"
	"fmt"
	"time"
)

// SerializeRows 将 sql.Rows 序列化为统一的 QueryResult 格式
func SerializeRows(rows *sql.Rows) (*QueryResult, error) {
	// 获取列信息
	columns, err := rows.Columns()
	if err != nil {
		return nil, fmt.Errorf("failed to get columns: %w", err)
	}

	columnTypes, err := rows.ColumnTypes()
	if err != nil {
		// ColumnTypes 可能不被所有驱动支持，使用列名作为降级处理
		return serializeRowsFallback(rows, columns)
	}

	// 构建列元数据
	colMetas := make([]ColumnMeta, len(columns))
	for i, ct := range columnTypes {
		colMetas[i] = ColumnMeta{
			Name:     ct.Name(),
			Type:     ct.DatabaseTypeName(),
			Nullable: true, // 需要进一步查询才能确定
		}
	}

	// 读取所有行
	var resultRows [][]interface{}
	for rows.Next() {
		// 创建值切片
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		// 扫描行数据
		if err := rows.Scan(valuePtrs...); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}

		// 转换特殊类型
		row := convertValues(values, columnTypes)
		resultRows = append(resultRows, row)
	}

	// 检查迭代错误
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	return &QueryResult{
		Columns: colMetas,
		Rows:    resultRows,
		Count:   len(resultRows),
	}, nil
}

// convertValues 转换值为 JSON 友好的格式
func convertValues(values []interface{}, columnTypes []*sql.ColumnType) []interface{} {
	result := make([]interface{}, len(values))

	for i, val := range values {
		result[i] = convertValue(val, columnTypes[i])
	}

	return result
}

// convertValue 转换单个值为 JSON 友好的格式
func convertValue(val interface{}, colType *sql.ColumnType) interface{} {
	if val == nil {
		return nil
	}

	switch v := val.(type) {
	case []byte:
		// 尝试判断是否为文本类型
		typeName := colType.DatabaseTypeName()
		if isTextType(typeName) {
			return string(v)
		}
		// 二进制数据使用 base64 编码
		return map[string]interface{}{
			"type": "binary",
			"data": base64.StdEncoding.EncodeToString(v),
		}
	case time.Time:
		// 时间类型转换为 ISO8601 字符串
		return v.Format(time.RFC3339Nano)
	case int64:
		// 大整数可能需要特殊处理
		return v
	case float64:
		return v
	case bool:
		return v
	case string:
		return v
	default:
		// 其他类型尝试转换为字符串
		return fmt.Sprintf("%v", v)
	}
}

// isTextType 判断数据库类型是否为文本类型
func isTextType(typeName string) bool {
	switch typeName {
	case "VARCHAR", "CHAR", "TEXT", "NVARCHAR", "NCHAR", "NTEXT",
		"TINYTEXT", "MEDIUMTEXT", "LONGTEXT",
		"VARCHAR2", "NVARCHAR2", "CLOB", "NCLOB",
		"STRING":
		return true
	default:
		return false
	}
}

// serializeRowsFallback 当 ColumnTypes 不可用时的降级序列化
func serializeRowsFallback(rows *sql.Rows, columns []string) (*QueryResult, error) {
	// 构建简单的列元数据（没有类型信息）
	colMetas := make([]ColumnMeta, len(columns))
	for i, name := range columns {
		colMetas[i] = ColumnMeta{
			Name:     name,
			Type:     "UNKNOWN",
			Nullable: true,
		}
	}

	// 读取所有行
	var resultRows [][]interface{}
	for rows.Next() {
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}

		// 简单转换，没有类型信息
		row := make([]interface{}, len(values))
		for i, val := range values {
			row[i] = convertValueWithoutType(val)
		}
		resultRows = append(resultRows, row)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	return &QueryResult{
		Columns: colMetas,
		Rows:    resultRows,
		Count:   len(resultRows),
	}, nil
}

// convertValueWithoutType 在没有类型信息的情况下转换值
func convertValueWithoutType(val interface{}) interface{} {
	if val == nil {
		return nil
	}

	switch v := val.(type) {
	case []byte:
		return string(v)
	case time.Time:
		return v.Format(time.RFC3339Nano)
	default:
		return v
	}
}
