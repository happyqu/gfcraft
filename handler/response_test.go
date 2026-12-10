package handler

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gvalid"
	"github.com/happyqu/gfcraft/utils/exception"
)

type domainError struct{}

func (domainError) Error() string   { return "domain failure" }
func (domainError) Code() int       { return 72005 }
func (domainError) Message() string { return "请求无效" }
func (domainError) Detail() any     { return "missing header" }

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
		{"wrapped interface", gerror.Wrap(domainError{}, "context"), 72005, "请求无效"},
		{"validation", validation, 50000, "名称不能为空"},
		{"explicit adminx message", gerror.New("请选择要删除的记录"), 50000, "请选择要删除的记录"},
		{"unexpected error", errors.New("private database connection details"), 50000, "操作失败"},
		{"database error", gerror.NewCode(gcode.CodeDbOperationError, "private SQL statement"), 50000, "操作失败"},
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
