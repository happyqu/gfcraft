// Package exception 定义统一的业务错误类型与构造方法。
//
// 业务错误由 Error / Errorf 构造，handler 通过 ServiceError 取出错误码与消息写入响应。
// Wrap / Wrapf 只负责为底层错误补充上下文，不改变错误身份。
package exception

import (
	"fmt"

	"github.com/gogf/gf/v2/errors/gerror"
)

// ServiceError 描述业务错误；handler 通过它取出错误码与消息。
type ServiceError interface {
	error
	Code() int
	Message() string
	Detail() any
}

// ServiceException 是默认的业务错误实现，未导出字段保证只能由本包构造。
type ServiceException struct {
	code    int
	message string
	detail  any
}

// 实现 error 接口，仅返回业务消息；code 由 Code() 提供给响应层。
func (c *ServiceException) Error() string {
	return c.message
}

// Code 返回业务错误码，供 handler 写入响应的 code 字段。
func (c *ServiceException) Code() int {
	return c.code
}

// Message 返回面向用户的错误消息。
func (c *ServiceException) Message() string {
	return c.message
}

// Detail 返回错误附带的扩展信息，当前构造路径不设置，恒为 nil。
func (c *ServiceException) Detail() any {
	return c.detail
}

// Error 构造业务错误，code 省略时默认为 50000。
func Error(msg string, code ...int) error {
	return &ServiceException{
		code:    errorCode(code),
		message: msg,
	}
}

// Errorf 按 fmt.Sprintf 规则格式化消息后构造业务错误，错误码默认 50000。
func Errorf(format string, args ...any) error {
	return Error(fmt.Sprintf(format, args...))
}

// Wrap 为底层错误补充上下文文本，cause 为 nil 时返回 nil。
//
// 它只做标注、不改变错误身份：errors.As / errors.Is 仍能穿过包装器找到内层业务错误，
// 因此外层标注不会覆盖内层的错误码与消息。包装结果本身不满足 ServiceError，
// 这是 FailByError 能正确取到内层业务码的前提，请勿改成携带 Code/Message 的类型。
func Wrap(cause error, text string) error {
	return gerror.Wrap(cause, text)
}

// Wrapf 按 fmt.Sprintf 规则格式化上下文文本后包装底层错误，cause 为 nil 时返回 nil。
func Wrapf(cause error, format string, args ...any) error {
	return gerror.Wrapf(cause, format, args...)
}

// errorCode 取调用方传入的第一个错误码，未传入时使用默认业务码。
func errorCode(code []int) int {
	if len(code) > 0 {
		return code[0]
	}
	return 50000
}
