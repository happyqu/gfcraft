package handler

import (
	"time"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/gvalid"
)

type resultData struct {
	Success   bool        `json:"success"`
	Code      int         `json:"code"`
	Msg       string      `json:"msg"`
	Message   string      `json:"message,omitempty"`
	Data      interface{} `json:"data"`
	Timestamp int64       `json:"timestamp"`
}

func Result(success bool, code int, msg string, data interface{}, r *ghttp.Request) *resultData {
	result := &resultData{
		Success: success,
		Code:    code,
		Msg:     msg,
		// Message:   msg,
		Timestamp: time.Now().Unix(),
	}

	if data != nil {
		result.Data = data
	}
	if r != nil {
		r.Response.WriteJson(result)
	}
	return result
}
func SuccessData(msg string, data interface{}) *resultData {
	return Result(true, 0, msg, data, nil)
}
func Success(msg string, data interface{}, r *ghttp.Request) *resultData {
	return Result(true, 0, msg, data, r)
}
func FailData(code int, msg string, data interface{}) *resultData {
	return Result(false, code, msg, data, nil)
}
func Fail(code int, msg string, data interface{}, r *ghttp.Request) *resultData {
	return Result(false, code, msg, data, r)
}

// ServiceError describes a business error, including errors wrapped by callers.
type ServiceError interface {
	error
	Code() int
	Message() string
	Detail() any
}

// FailByError applies the shared error policy for controllers and handler adapters.
func FailByError(err error, defaultMsg string, r *ghttp.Request) *resultData {
	if defaultMsg == "" {
		defaultMsg = "系统错误"
	}
	if err == nil {
		return Fail(50000, defaultMsg, nil, r)
	}

	var serviceErr ServiceError
	if gerror.As(err, &serviceErr) {
		return Fail(serviceErr.Code(), serviceErr.Message(), serviceErr.Detail(), r)
	}
	var validationErr gvalid.Error
	if gerror.As(err, &validationErr) {
		return Fail(50000, validationErr.Error(), nil, r)
	}
	// Explicit uncoded GoFrame errors are also used for user-facing adminx validation.
	var frameworkErr *gerror.Error
	if gerror.As(err, &frameworkErr) && gerror.Code(err) == gcode.CodeNil {
		return Fail(50000, gerror.Current(err).Error(), nil, r)
	}

	return Fail(50000, defaultMsg, nil, r)
}
