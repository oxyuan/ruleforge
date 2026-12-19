package engine

import "fmt"

// ValidationError 描述规则校验失败的位置，TokenIndex 从 0 开始，-1 表示规则整体错误。
type ValidationError struct {
	TokenIndex int
	Message    string
}

func (e *ValidationError) Error() string {
	return e.Message
}

func newValidationError(index int, format string, args ...any) error {
	return &ValidationError{TokenIndex: index, Message: fmt.Sprintf(format, args...)}
}
