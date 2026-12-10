package handler

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/gogf/gf/v2/util/gvalid"
	"github.com/happyqu/gfcraft/utils/exception"
)

type domainError struct{}

func (domainError) Error() string   { return "domain failure" }
func (domainError) Code() int       { return 72005 }
func (domainError) Message() string { return "请求无效" }
func (domainError) Detail() any     { return "missing header" }

// 编译期断言：exception 包构造的业务错误与本包声明的 ServiceError 方法集必须一致。
// 两份接口是重复声明（见 response.go 注释），此断言保证它们不会悄悄漂移。
var (
	_ ServiceError           = domainError{}
	_ exception.ServiceError = domainError{}
)

// TestExceptionErrorSatisfiesHandlerServiceError 守住跨包契约：
// exception 包产出的业务错误必须能被本包分派，否则业务码会静默退化为 50000。
func TestExceptionErrorSatisfiesHandlerServiceError(t *testing.T) {
	var serviceErr ServiceError
	if !errors.As(exception.Error("余额不足", 72001), &serviceErr) {
		t.Fatal("exception 构造的业务错误未满足 handler.ServiceError")
	}
	if serviceErr.Code() != 72001 || serviceErr.Message() != "余额不足" {
		t.Fatalf("code=%d message=%q", serviceErr.Code(), serviceErr.Message())
	}
}

func TestFailByErrorUnwrapsBusinessErrorsAndPreservesValidation(t *testing.T) {
	validation := gvalid.New().Data("").Rules("required").Messages("名称不能为空").Run(context.Background())
	for _, tc := range []struct {
		name     string
		err      error
		wantCode int
		wantMsg  string
	}{
		{"business", exception.Error("余额不足", 72001), 72001, "余额不足"},
		{"wrapped business", fmt.Errorf("operation: %w", exception.Error("余额不足", 72001)), 72001, "余额不足"},
		{"wrapped interface", exception.Wrap(domainError{}, "context"), 72005, "请求无效"},
		{"wrapped validation", exception.Wrap(validation, "提交失败"), 50000, "名称不能为空"},
		{"validation", validation, 50000, "名称不能为空"},
		{"unexpected error", errors.New("private database connection details"), 50000, "操作失败"},
		{"nil", nil, 50000, "操作失败"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := FailByError(tc.err, "操作失败", nil)
			if res.Success || res.Code != tc.wantCode || res.Msg != tc.wantMsg {
				t.Fatalf("response = %#v, want code=%d msg=%q", res, tc.wantCode, tc.wantMsg)
			}
		})
	}
	if res := FailByError(fmt.Errorf("wrapped: %w", domainError{}), "", nil); res.Data != "missing header" {
		t.Fatalf("business details lost: %#v", res)
	}
	if res := FailByError(nil, "", nil); res.Msg != "系统错误" {
		t.Fatalf("empty fallback = %q", res.Msg)
	}
}
