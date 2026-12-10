package transport

import (
	"context"

	"github.com/gogf/gf/v2/net/ghttp"

	engine "github.com/happyqu/gfcraft/adminx/internal/engine"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	"github.com/happyqu/gfcraft/adminx/internal/schema"
)

type formPageSchemaRes struct {
	Schema schema.FormPageSchema `json:"schema"`
}

type formValueRes struct {
	Value pageconfig.FormData `json:"value"`
}

type formOptionsRes struct {
	Options pageconfig.Options `json:"options"`
}

type formSubmitReq map[string]any

type formSubmitRes struct {
	*pageconfig.FormResult
}

func getFormPageSchema(ctx context.Context, page pageconfig.AdminFormPage) (*formPageSchemaRes, error) {
	return &formPageSchemaRes{
		Schema: schema.BuildFormPageRequestSchema(ctx, page),
	}, nil
}

func getFormValue(ctx context.Context, page pageconfig.AdminFormPage) (*formValueRes, error) {
	value, err := engine.GetFormValue(ctx, page)
	if err != nil {
		return nil, err
	}
	return &formValueRes{Value: value}, nil
}

func submitForm(ctx context.Context, page pageconfig.AdminFormPage, req *formSubmitReq) (*formSubmitRes, error) {
	result, err := engine.SubmitForm(ctx, page, map[string]any(*req))
	if err != nil {
		return nil, err
	}
	return &formSubmitRes{FormResult: result}, nil
}

func getFormOptions(ctx context.Context, page pageconfig.AdminFormPage, fieldName string, params map[string]any) (*formOptionsRes, error) {
	options, err := engine.GetFormOptions(ctx, page, fieldName, params)
	if err != nil {
		return nil, err
	}
	return &formOptionsRes{Options: options}, nil
}

func formRequestMap(request *ghttp.Request) formSubmitReq {
	return formSubmitReq(request.GetMap())
}
