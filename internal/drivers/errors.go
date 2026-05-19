package drivers

import (
	"strings"

	"github.com/rdatastation/rdata-sidecar/internal/common"
)

// WrapDriverError 将驱动层错误包装为SidecarError
//
// 参数：
//   - err: 原始错误
//   - operation: 操作描述（如"连接数据库"、"执行查询"）
//
// 返回：
//   - error: 如果err为nil则返回nil，否则返回包装后的SidecarError
func WrapDriverError(err error, operation string) error {
	if err == nil {
		return nil
	}

	// 如果已经是SidecarError，直接返回
	if _, ok := err.(*common.SidecarError); ok {
		return err
	}

	// 根据错误类型选择合适的错误码
	var code common.ErrorCode
	errStr := err.Error()

	switch {
	case containsAny(errStr, []string{"connection", "connect", "ping", "dial"}):
		code = common.ConnectorConnectionError
	case containsAny(errStr, []string{"query", "select", "insert", "update", "delete", "exec"}):
		code = common.ConnectorQueryError
	case containsAny(errStr, []string{"not found", "doesn't exist", "no such"}):
		code = common.ConnectorNotFoundError
	default:
		code = common.InternalError
	}

	return common.NewSidecarError(
		code,
		operation+"失败",
		err.Error(),
	)
}

// containsAny 检查字符串s是否包含substrings中的任意一个子串
func containsAny(s string, substrings []string) bool {
	sLower := strings.ToLower(s)
	for _, sub := range substrings {
		if strings.Contains(sLower, strings.ToLower(sub)) {
			return true
		}
	}
	return false
}
