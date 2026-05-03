package zerr

import "fmt"

/*
	对错误码统一定义
*/

type Code string

const (
	ConfigError     Code = "CONFIG_ERROR"
	DependencyError Code = "DEPENDENCY_ERROR"
	RuntimeError    Code = "RUNTIME_ERROR"
	InternalError   Code = "INTERNAL_ERROR"
)

type Error struct {
	Code    Code
	Message string
	Cause   error
}

func (e *Error) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

func (e *Error) Unwrap() error {
	return e.Cause
}

func New(code Code, message string) *Error {
	return &Error{
		Code:    code,
		Message: message,
	}
}

func Wrap(code Code, msg string, cause error) *Error {
	return &Error{Code: code, Message: msg, Cause: cause}
}
