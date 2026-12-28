// Package dto 定义 AdminX 执行层与传输层之间的请求和响应结构。
//
// 本包不访问数据库、HTTP 或运行时上下文，避免传输层反向依赖执行实现。
package dto

import (
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	"github.com/happyqu/gfcraft/adminx/internal/schema"
)

// ListInput 是配置型列表请求。
type ListInput struct {
	TrashMode string         `json:"trashMode"`
	Page      int            `json:"page"`
	PageSize  int            `json:"pageSize"`
	SortBy    string         `json:"sortBy"`
	SortDir   string         `json:"sortDir"`
	IDs       []int          `json:"ids"`
	Filters   map[string]any `json:"filters"`
	Columns   []string       `json:"columns"`
}

// ListOutput 是配置型列表响应。
type ListOutput struct {
	List   []map[string]any          `json:"list"`
	Total  int                       `json:"total"`
	Header *schema.GridSectionSchema `json:"header,omitempty"`
	Footer *schema.GridSectionSchema `json:"footer,omitempty"`
}

// DetailInput 是配置型详情请求。
type DetailInput struct {
	ID int `json:"id"`
}

// DetailOutput 是配置型详情响应。
type DetailOutput struct {
	Record map[string]any `json:"record"`
}

// CreateInput 是配置型创建请求。
type CreateInput map[string]any

// CreateOutput 是配置型创建响应。
type CreateOutput struct {
	ID int `json:"id"`
	*pageconfig.FormResult
}

// UpdateInput 是配置型更新请求。
type UpdateInput map[string]any

// UpdateOutput 是配置型更新响应。
type UpdateOutput struct {
	*pageconfig.FormResult
	Locks map[string]any `json:"locks,omitempty"`
}

// InlineUpdateInput 是配置型列表行内编辑请求。
type InlineUpdateInput struct {
	ID    int            `json:"id"`
	Field string         `json:"field"`
	Value any            `json:"value"`
	Locks map[string]any `json:"locks"`
}

// InlineUpdateOutput 是配置型列表行内编辑响应。
type InlineUpdateOutput = UpdateOutput

// DeleteInput 是配置型删除请求。
type DeleteInput struct {
	ID int `json:"id"`
}

// DeleteOutput 是配置型删除响应。
type DeleteOutput struct {
	*pageconfig.FormResult
}

// BatchDeleteInput 是配置型批量删除请求。
type BatchDeleteInput struct {
	IDs []int `json:"ids"`
}

// BatchDeleteOutput 是配置型批量删除响应。
type BatchDeleteOutput struct {
	*pageconfig.FormResult
}

// ExportDataOutput 是配置型默认导出数据响应。
type ExportDataOutput struct {
	List []map[string]any `json:"list"`
}

// OptionsOutput 是字段动态选项响应。
type OptionsOutput struct {
	Options pageconfig.Options `json:"options"`
}
