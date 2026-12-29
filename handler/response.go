package handler

import (
	"errors"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/gvalid"
	"github.com/happyqu/gfcraft/logservice"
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
//
// 这里有意重复声明而非复用 exception.ServiceError：接口在消费侧定义可让 handler
// 不依赖 utils 层，也允许任意类型（如测试桩）无需 import exception 就参与分派。
// 两份接口的方法集必须保持一致，response_test.go 中的编译期断言负责守住这一点。
type ServiceError interface {
	error
	Code() int
	Message() string
	Detail() any
}

// FailByError applies the shared error policy for controllers and handler adapters.
//
// 注意：只有用 exception.Error / exception.Errorf 构造的业务错误才会把消息透给前端，
// 裸 errors.New / fmt.Errorf 一律退化为 defaultMsg，避免内部细节泄漏。
func FailByError(err error, defaultMsg string, r *ghttp.Request) *resultData {
	if defaultMsg == "" {
		defaultMsg = "系统错误"
	}
	if err == nil {
		return Fail(50000, defaultMsg, nil, r)
	}

	var serviceErr ServiceError
	if errors.As(err, &serviceErr) {
		return Fail(serviceErr.Code(), serviceErr.Message(), serviceErr.Detail(), r)
	}
	var validationErr gvalid.Error
	if errors.As(err, &validationErr) {
		return Fail(50000, validationErr.Error(), nil, r)
	}

	if r != nil {
		logservice.Default().Errorf(r.Context(), "请求处理失败: %q", gerror.Cause(err))
	}
	return Fail(50000, defaultMsg, nil, r)
}
