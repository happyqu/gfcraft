package exception

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/util/gvalid"
)

// 编译期断言：ServiceException 必须满足 ServiceError 接口。
var _ ServiceError = (*ServiceException)(nil)

func TestErrorUsesDefaultCode(t *testing.T) {
	err := Error("操作失败")
	if err.Error() != "操作失败" {
		t.Fatalf("Error() = %q, want 操作失败", err.Error())
	}
	var serviceErr ServiceError
	if !errors.As(err, &serviceErr) {
		t.Fatal("Error() 未满足 ServiceError")
	}
	if serviceErr.Code() != 50000 || serviceErr.Message() != "操作失败" {
		t.Fatalf("code=%d message=%q", serviceErr.Code(), serviceErr.Message())
	}
}

func TestErrorKeepsExplicitCode(t *testing.T) {
	var serviceErr ServiceError
	if !errors.As(Error("余额不足", 72001), &serviceErr) {
		t.Fatal("Error() 未满足 ServiceError")
	}
	if serviceErr.Code() != 72001 {
		t.Fatalf("code = %d, want 72001", serviceErr.Code())
	}
}

func TestErrorfFormatsMessage(t *testing.T) {
	var serviceErr ServiceError
	if !errors.As(Errorf("菜单模块 %s 的 title 不能为空", "cms"), &serviceErr) {
		t.Fatal("Errorf() 未满足 ServiceError")
	}
	if serviceErr.Message() != "菜单模块 cms 的 title 不能为空" {
		t.Fatalf("message = %q", serviceErr.Message())
	}
	if serviceErr.Code() != 50000 {
		t.Fatalf("code = %d, want 50000", serviceErr.Code())
	}
}

func TestDetailIsNil(t *testing.T) {
	if detail := Error("x").(*ServiceException).Detail(); detail != nil {
		t.Fatalf("Detail() = %#v, want nil", detail)
	}
}

func TestWrapNilReturnsNil(t *testing.T) {
	if err := Wrap(nil, "上下文"); err != nil {
		t.Fatalf("Wrap(nil) = %v, want nil", err)
	}
	if err := Wrapf(nil, "上下文 %d", 1); err != nil {
		t.Fatalf("Wrapf(nil) = %v, want nil", err)
	}
}

func TestWrapKeepsCauseInMessage(t *testing.T) {
	err := Wrap(errors.New("connection refused"), "读取菜单配置失败")
	// 上下文文本与底层原因都应体现在错误文本中，便于排查。
	if !strings.Contains(err.Error(), "读取菜单配置失败") || !strings.Contains(err.Error(), "connection refused") {
		t.Fatalf("Wrap() = %q", err.Error())
	}
}

// TestWrapDoesNotMaskInnerBusinessCode 守住最关键的约定：
// 包装器自身不能实现 ServiceError，否则 errors.As 会先命中外层，
// 内层业务的错误码与消息将被永久遮蔽。
func TestWrapDoesNotMaskInnerBusinessCode(t *testing.T) {
	inner := Error("余额不足", 72001)
	outer := Wrap(inner, "扣款失败")

	if _, ok := outer.(ServiceError); ok {
		t.Fatal("包装器不得实现 ServiceError，否则会遮蔽内层业务码")
	}
	var serviceErr ServiceError
	if !errors.As(outer, &serviceErr) {
		t.Fatal("errors.As 未能穿透包装器")
	}
	if serviceErr.Code() != 72001 || serviceErr.Message() != "余额不足" {
		t.Fatalf("内层业务错误被遮蔽: code=%d message=%q", serviceErr.Code(), serviceErr.Message())
	}
}

func TestWrapfDoesNotMaskInnerBusinessCode(t *testing.T) {
	inner := Error("角色不存在", 72002)
	outer := Wrapf(inner, "同步菜单 %s 失败", "system")

	if _, ok := outer.(ServiceError); ok {
		t.Fatal("包装器不得实现 ServiceError")
	}
	var serviceErr ServiceError
	if !errors.As(outer, &serviceErr) {
		t.Fatal("errors.As 未能穿透包装器")
	}
	if serviceErr.Code() != 72002 {
		t.Fatalf("code = %d, want 72002", serviceErr.Code())
	}
}

func TestWrapPreservesErrorsIs(t *testing.T) {
	sentinel := errors.New("sentinel")
	if !errors.Is(Wrap(sentinel, "上下文"), sentinel) {
		t.Fatal("包装后丢失了原始错误")
	}
}

// TestWrapPassesThroughValidationError 覆盖 handle 层依赖的行为：
// 包装后的 gvalid.Error 仍能被 errors.As 取出。
func TestWrapPassesThroughValidationError(t *testing.T) {
	validation := gvalid.New().Data("").Rules("required").Messages("名称不能为空").Run(context.Background())
	if validation == nil {
		t.Fatal("校验未产生错误")
	}
	wrapped := Wrap(validation, "提交失败")

	var validationErr gvalid.Error
	if !errors.As(wrapped, &validationErr) {
		t.Fatal("errors.As 未能取出 gvalid.Error")
	}
	if validationErr.Error() != "名称不能为空" {
		t.Fatalf("validation = %q", validationErr.Error())
	}
}
