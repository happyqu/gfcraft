package query

import (
	"context"
	"math"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/util/gconv"

	"github.com/happyqu/gfcraft/adminx/internal/access"
	"github.com/happyqu/gfcraft/adminx/internal/engine/dto"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	"github.com/happyqu/gfcraft/utils/exception"
)

// ApplyFilters 应用快捷搜索、预设范围和字段筛选。
func ApplyFilters(ctx context.Context, model *gdb.Model, page pageconfig.Page, filter *pageconfig.Filter, req *dto.ListInput) (*gdb.Model, error) {
	if req == nil {
		return model, nil
	}
	var err error
	if err := CheckFilterPermissions(ctx, filter, req); err != nil {
		return nil, err
	}
	model, err = applyQuickSearch(ctx, model, page, req.Filters[pageconfig.FilterSearchParam])
	if err != nil {
		return nil, err
	}
	if selected := req.Filters[pageconfig.FilterScopeParam]; !pageconfig.IsEmptyValue(selected) {
		name, err := filterScalar(selected)
		if err != nil {
			return nil, err
		}
		var scope *pageconfig.FilterScope
		if filter != nil {
			for _, candidate := range filter.Scopes {
				if candidate != nil && candidate.Name == gconv.String(name) {
					scope = candidate
					break
				}
			}
		}
		if scope == nil || scope.Handler == nil {
			return nil, exception.Error("预设筛选不存在")
		}
		model, err = scope.Handler(ctx, model)
		if err != nil {
			return nil, err
		}
		if model == nil {
			return nil, exception.Error("预设筛选未返回查询模型")
		}
	}
	if filter == nil {
		return model, nil
	}
	for _, field := range filter.Fields {
		value := req.Filters[pageconfig.ClientFieldName(field.Name)]
		if field.Operator == pageconfig.FilterBetween {
			start, end, rangeErr := filterRangeValues(field, req)
			if rangeErr != nil {
				return nil, rangeErr
			}
			if pageconfig.IsEmptyValue(start) && pageconfig.IsEmptyValue(end) {
				continue
			}
			value = []any{start, end}
		} else if pageconfig.IsEmptyValue(value) {
			continue
		}
		if field.ApplyFn != nil {
			model, err = field.ApplyFn(ctx, model, value)
		} else if field.Operator == pageconfig.FilterBetween {
			model, err = applyBetweenFilter(model, page, field, req)
		} else {
			model, err = applyFilterPredicate(model, page, field, value)
		}
		if err != nil {
			return nil, err
		}
		if model == nil {
			return nil, exception.Errorf("筛选字段 %s 未返回查询模型", field.Label)
		}
	}
	return model, nil
}

func applyQuickSearch(ctx context.Context, model *gdb.Model, page pageconfig.Page, input any) (*gdb.Model, error) {
	grid := page.Grid()
	if grid == nil || len(grid.QuickSearch) == 0 || pageconfig.IsEmptyValue(input) {
		return model, nil
	}
	value, err := filterScalar(input)
	if err != nil {
		return nil, err
	}
	builder := model.Builder()
	fields := access.VisibleQuickSearch(ctx, page, grid)
	if len(fields) == 0 {
		return model, nil
	}
	for index, field := range fields {
		column := pageconfig.QueryMainColumnName(page, field)
		if index == 0 {
			builder = builder.WhereLike(column, "%"+gconv.String(value)+"%")
		} else {
			builder = builder.WhereOrLike(column, "%"+gconv.String(value)+"%")
		}
	}
	return model.Where(builder), nil
}

func applyFilterPredicate(model *gdb.Model, page pageconfig.Page, field *pageconfig.FilterField, input any) (*gdb.Model, error) {
	column := pageconfig.QueryMainColumn(page, field.Field)
	if field.Operator == pageconfig.FilterIn || field.Operator == pageconfig.FilterNotIn {
		values, err := filterList(input)
		if err != nil {
			return nil, err
		}
		if len(values) == 0 {
			return model, nil
		}
		if field.Operator == pageconfig.FilterIn {
			return model.WhereIn(column, values), nil
		}
		return model.WhereNotIn(column, values), nil
	}
	value, err := filterScalar(input)
	if err != nil {
		return nil, err
	}
	if field.Type == pageconfig.FormFieldDate {
		return applyDateFilter(model, column, field.Operator, value)
	}
	if field.Type == pageconfig.FormFieldDatetime {
		parsed, err := filterDatetime(value)
		if err != nil {
			return nil, err
		}
		value = parsed.Format("2006-01-02 15:04:05.999999999")
	}
	if field.Type == pageconfig.FormFieldTime {
		if _, err := filterTime(value); err != nil {
			return nil, err
		}
	}
	if field.Type == pageconfig.FormFieldNumber {
		if _, err := filterNumber(value); err != nil {
			return nil, err
		}
	}
	switch field.Operator {
	case pageconfig.FilterEqual:
		return model.Where(column, value), nil
	case pageconfig.FilterNotEqual:
		return model.WhereNot(column, value), nil
	case pageconfig.FilterGt:
		return model.WhereGT(column, value), nil
	case pageconfig.FilterGte:
		return model.WhereGTE(column, value), nil
	case pageconfig.FilterLt:
		return model.WhereLT(column, value), nil
	case pageconfig.FilterLte:
		return model.WhereLTE(column, value), nil
	case pageconfig.FilterLike:
		return model.WhereLike(column, "%"+gconv.String(value)+"%"), nil
	case pageconfig.FilterStartsWith:
		return model.WhereLike(column, gconv.String(value)+"%"), nil
	case pageconfig.FilterEndsWith:
		return model.WhereLike(column, "%"+gconv.String(value)), nil
	default:
		return nil, exception.Errorf("筛选字段 %s 的操作符 %s 不受支持", field.Label, field.Operator)
	}
}

func filterRangeValues(field *pageconfig.FilterField, req *dto.ListInput) (any, any, error) {
	params, ok := field.Props["rangeParams"].(map[string]any)
	if !ok {
		params = pageconfig.DefaultRangeParams(field.Name)
	}
	start, end := req.Filters[gconv.String(params["start"])], req.Filters[gconv.String(params["end"])]
	if pair, ok := req.Filters[pageconfig.ClientFieldName(field.Name)]; ok && !pageconfig.IsEmptyValue(pair) && start == nil && end == nil {
		values := reflect.ValueOf(pair)
		if (values.Kind() != reflect.Array && values.Kind() != reflect.Slice) || values.Len() != 2 {
			return nil, nil, exception.Errorf("%s的范围必须包含起始值和结束值", field.Label)
		}
		start, end = values.Index(0).Interface(), values.Index(1).Interface()
	}
	return start, end, nil
}

func applyBetweenFilter(model *gdb.Model, page pageconfig.Page, field *pageconfig.FilterField, req *dto.ListInput) (*gdb.Model, error) {
	start, end, err := filterRangeValues(field, req)
	if err != nil {
		return nil, err
	}
	hasStart, hasEnd := !pageconfig.IsEmptyValue(start), !pageconfig.IsEmptyValue(end)
	column := pageconfig.QueryMainColumn(page, field.Field)
	if !hasStart && !hasEnd {
		return model, nil
	}
	var low, high float64
	var startTime, endTime time.Time
	for index, input := range []any{start, end} {
		if pageconfig.IsEmptyValue(input) {
			continue
		}
		value, err := filterScalar(input)
		if err != nil {
			return nil, err
		}
		switch field.Type {
		case pageconfig.FilterFieldNumberRange, pageconfig.FormFieldNumber:
			number, err := filterNumber(value)
			if err != nil {
				return nil, err
			}
			if index == 0 {
				low, start = number, value
			} else {
				high, end = number, value
			}
		case pageconfig.FormFieldDateRange, pageconfig.FormFieldDate:
			parsed, err := filterDate(value)
			if err != nil {
				return nil, err
			}
			if index == 0 {
				startTime, start = parsed, parsed.Format("2006-01-02")
			} else {
				endTime, end = parsed, parsed.AddDate(0, 0, 1).Format("2006-01-02")
			}
		case pageconfig.FormFieldDatetimeRange, pageconfig.FormFieldDatetime:
			parsed, err := filterDatetime(value)
			if err != nil {
				return nil, err
			}
			if index == 0 {
				startTime, start = parsed, parsed.Format("2006-01-02 15:04:05.999999999")
			} else {
				endTime, end = parsed, parsed.Format("2006-01-02 15:04:05.999999999")
			}
		case pageconfig.FormFieldTimeRange, pageconfig.FormFieldTime:
			parsed, err := filterTime(value)
			if err != nil {
				return nil, err
			}
			if index == 0 {
				startTime, start = parsed, value
			} else {
				endTime, end = parsed, value
			}
		default:
			if index == 0 {
				start = value
			} else {
				end = value
			}
		}
	}
	if hasStart && hasEnd {
		if (field.Type == pageconfig.FilterFieldNumberRange || field.Type == pageconfig.FormFieldNumber) && low > high {
			return nil, exception.Errorf("%s的起始值不能大于结束值", field.Label)
		}
		if !startTime.IsZero() && startTime.After(endTime) {
			return nil, exception.Errorf("%s的开始时间不能晚于结束时间", field.Label)
		}
	}
	if hasStart {
		model = model.WhereGTE(column, start)
	}
	if hasEnd {
		if field.Type == pageconfig.FormFieldDateRange || field.Type == pageconfig.FormFieldDate {
			model = model.WhereLT(column, end)
		} else {
			model = model.WhereLTE(column, end)
		}
	}
	return model, nil
}

func applyDateFilter(model *gdb.Model, column, operator string, input any) (*gdb.Model, error) {
	date, err := filterDate(input)
	if err != nil {
		return nil, err
	}
	start, next := date.Format("2006-01-02"), date.AddDate(0, 0, 1).Format("2006-01-02")
	switch operator {
	case pageconfig.FilterEqual:
		return model.WhereGTE(column, start).WhereLT(column, next), nil
	case pageconfig.FilterNotEqual:
		return model.Where(model.Builder().WhereLT(column, start).WhereOrGTE(column, next)), nil
	case pageconfig.FilterGt:
		return model.WhereGTE(column, next), nil
	case pageconfig.FilterGte:
		return model.WhereGTE(column, start), nil
	case pageconfig.FilterLt:
		return model.WhereLT(column, start), nil
	case pageconfig.FilterLte:
		return model.WhereLT(column, next), nil
	default:
		return nil, exception.Error("日期筛选不支持该操作符")
	}
}

func filterScalar(value any) (any, error) {
	if value == nil {
		return nil, exception.Error("筛选值不能为空")
	}
	switch reflect.TypeOf(value).Kind() {
	case reflect.String, reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64, reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Float32, reflect.Float64:
		return value, nil
	default:
		return nil, exception.Error("筛选值必须是单个值")
	}
}

func filterList(value any) ([]any, error) {
	if text, ok := value.(string); ok {
		if text == "" {
			return nil, nil
		}
		value = strings.Split(text, ",")
	}
	if value == nil {
		return nil, nil
	}
	list := reflect.ValueOf(value)
	if list.Kind() != reflect.Slice && list.Kind() != reflect.Array {
		return nil, exception.Error("多选筛选必须是数组")
	}
	values := make([]any, 0, list.Len())
	for index := 0; index < list.Len(); index++ {
		item := list.Index(index).Interface()
		if pageconfig.IsEmptyValue(item) {
			continue
		}
		scalar, err := filterScalar(item)
		if err != nil {
			return nil, err
		}
		values = append(values, scalar)
	}
	return values, nil
}

func filterDate(value any) (time.Time, error) {
	parsed, err := time.ParseInLocation("2006-01-02", gconv.String(value), time.Local)
	if err != nil {
		return time.Time{}, exception.Error("日期格式必须为 YYYY-MM-DD")
	}
	return parsed, nil
}

func filterDatetime(value any) (time.Time, error) {
	for _, layout := range []string{"2006-01-02 15:04:05.999999999", time.RFC3339Nano} {
		if parsed, err := time.ParseInLocation(layout, gconv.String(value), time.Local); err == nil {
			return parsed.In(time.Local), nil
		}
	}
	return time.Time{}, exception.Error("时间格式必须为 YYYY-MM-DD HH:mm:ss 或 RFC3339")
}

func filterTime(value any) (time.Time, error) {
	const layout = "15:04:05"
	text := gconv.String(value)
	parsed, err := time.Parse(layout, text)
	if err != nil || parsed.Format(layout) != text {
		return time.Time{}, exception.Error("时刻格式必须为 HH:mm:ss")
	}
	return parsed, nil
}

func filterNumber(value any) (float64, error) {
	number, err := strconv.ParseFloat(gconv.String(value), 64)
	if err != nil || math.IsNaN(number) || math.IsInf(number, 0) {
		return 0, exception.Error("数值筛选必须是有效数字")
	}
	return number, nil
}

// CheckFilterPermissions 拒绝客户端对不可见筛选字段的探测。
func CheckFilterPermissions(ctx context.Context, filter *pageconfig.Filter, req *dto.ListInput) error {
	if filter == nil || req == nil {
		return nil
	}
	for _, field := range filter.Fields {
		if access.CanView(ctx, field.Field) {
			continue
		}
		keys := []string{field.Name, pageconfig.ClientFieldName(field.Name)}
		if field.Operator == pageconfig.FilterBetween {
			params, ok := field.Props["rangeParams"].(map[string]any)
			if !ok {
				params = pageconfig.DefaultRangeParams(field.Name)
			}
			keys = append(keys, gconv.String(params["start"]), gconv.String(params["end"]))
		}
		for _, key := range keys {
			if _, submitted := req.Filters[key]; submitted {
				return access.FieldForbidden()
			}
		}
	}
	return nil
}
