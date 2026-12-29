package engine

import (
	"context"
	"database/sql"
	"encoding/json"
	"math"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/happyqu/gfcraft/logservice"

	"github.com/happyqu/gfcraft/adminx/internal/access"
	"github.com/happyqu/gfcraft/adminx/internal/engine/export"
	"github.com/happyqu/gfcraft/adminx/internal/engine/form"
	"github.com/happyqu/gfcraft/adminx/internal/engine/query"
	"github.com/happyqu/gfcraft/adminx/internal/engine/record"
	"github.com/happyqu/gfcraft/adminx/internal/engine/relation"
	"github.com/happyqu/gfcraft/adminx/internal/engine/source"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	"github.com/happyqu/gfcraft/adminx/internal/upload"
	"github.com/happyqu/gfcraft/utils/exception"
)

// GetList 获取配置型列表。
func GetList(ctx context.Context, page pageconfig.Page, req *ListInput) (*ListOutput, error) {
	ctx = access.WithFieldAuthorization(ctx)
	sortReq, err := query.AuthorizedSort(ctx, page, req)
	if err != nil {
		return nil, err
	}
	model, deleteField, err := query.NewListModel(ctx, page, req.TrashMode)
	if err != nil {
		return nil, err
	}
	model, err = query.ApplyFilters(ctx, model, page, page.Filter(), req)
	if err != nil {
		return nil, err
	}
	sections, err := query.RenderSections(ctx, page, model)
	if err != nil {
		return nil, err
	}
	pageNum := req.Page
	if pageNum <= 0 {
		pageNum = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		if grid := page.Grid(); grid != nil {
			pageSize = grid.PageSize
		}
	}
	pageSize = source.BoundedLimit(pageSize, 20, source.ConfiguredLimit(ctx, "adminx.list.maxPageSize", source.DefaultMaxPageSize))

	countModel := model.Clone()
	model = query.ApplySelect(model, page)
	includeTrash := deleteField.Name != ""
	deletedKey := deleteField.Name
	q := pageconfig.ConfiguredQuery(page)
	if includeTrash && q != nil && len(q.SelectValues) > 0 {
		deletedKey = query.DeleteAlias
		model = model.Fields(pageconfig.QueryMainColumnName(page, deleteField.Name) + " AS " + deletedKey)
	}
	model = query.ApplySort(model, page, sortReq)
	var records gdb.Result
	var total int
	if q != nil && q.UsingValue != nil {
		// Using 可直接指定聚合列。计数时清除投影，避免生成 COUNT(id, COUNT(...))。
		if pageNum-1 > math.MaxInt/pageSize {
			return nil, exception.Error("页码超出范围")
		}
		records, total, err = model.Page(pageNum, pageSize).AllAndCount(false)
	} else {
		total, err = countModel.Count()
		if err == nil {
			records, err = readListPage(model, page, sortReq, pageNum, pageSize, total)
		}
	}
	if err != nil {
		return nil, err
	}
	list, err := record.NormalizeRecords(ctx, page, records)
	if err != nil {
		return nil, err
	}
	showTime := includeTrash && access.QueryFieldVisible(ctx, access.PagePermissionFields(page), deleteField.Name)
	for i, row := range list {
		if includeTrash {
			value, ok := records[i][deletedKey]
			if !ok {
				return nil, exception.Error("查询结果缺少主表删除时间")
			}
			deleted := deleteField.IsDeleted(value)
			row["_deleted"] = deleted
			if showTime && deleted {
				row["_deletedAt"] = deleteField.DisplayTime(value)
			}
		}
		if err := record.ResolveStorageFields(ctx, page, row); err != nil {
			return nil, err
		}
	}
	return &ListOutput{List: list, Total: total, Header: sections.Header, Footer: sections.Footer}, nil
}

// GetDetail 获取配置型详情。
func GetDetail(ctx context.Context, page pageconfig.Page, req *DetailInput) (*DetailOutput, error) {
	return readRecord(ctx, page, req, false)
}

// GetEditDetail 获取编辑弹窗使用的详情。
func GetEditDetail(ctx context.Context, page pageconfig.Page, req *DetailInput) (*DetailOutput, error) {
	ctx = access.WithFieldAuthorization(ctx)
	if !access.PageUpdateAllowed(ctx, page) {
		return nil, access.FieldForbidden()
	}
	return readRecord(ctx, page, req, true)
}

// detailResponseFields 只返回详情声明的字段，并为复合表单字段补充实际数据列。
func detailResponseFields(ctx context.Context, page pageconfig.Page, form *pageconfig.Form, authorized bool) ([]pageconfig.Field, map[string]bool) {
	detail := pageconfig.EffectiveDetail(page, page.Grid(), form)
	fields := make([]pageconfig.Field, 0, len(detail.Fields))
	allowed := map[string]bool{"id": true}
	seen := map[string]bool{}
	add := func(field pageconfig.Field) {
		name := pageconfig.ClientFieldName(field.Name)
		if seen[name] {
			return
		}
		seen[name] = true
		fields = append(fields, field)
		allowed[name] = true
	}
	for _, field := range detail.Fields {
		if authorized && !access.CanView(ctx, field.Field) {
			continue
		}
		add(field.Field)
		if form == nil {
			continue
		}
		for _, candidate := range form.Fields {
			if candidate.Name != field.Name {
				continue
			}
			if authorized && !access.CanView(ctx, candidate.Field) {
				continue
			}
			for _, name := range pageconfig.MappedFormTargets(candidate) {
				add(pageconfig.NewField(name))
			}
		}
	}
	return fields, allowed
}

func readRecord(ctx context.Context, page pageconfig.Page, req *DetailInput, edit bool) (*DetailOutput, error) {
	ctx = access.WithFieldAuthorization(ctx)
	operation := "detail"
	if edit {
		operation = "Update"
	}
	if err := requirePageCapability(page, operation); err != nil {
		return nil, err
	}
	hasPermissions := len(access.PagePermissionFields(page)) > 0
	if hasPermissions && !edit {
		if actions := pageconfig.PageActions(page); actions != nil && !actions.DetailEnabled {
			return nil, access.FieldForbidden()
		}
	}
	model, err := query.NewModel(ctx, page)
	if err != nil {
		return nil, err
	}
	model = query.ApplySelect(model, page)
	item, err := model.Where(pageconfig.QueryMainColumnName(page, "id"), req.ID).One()
	if err != nil {
		return nil, err
	}
	if len(item) == 0 {
		return nil, exception.Error("记录不存在")
	}

	formConfig := page.Form()
	var fields []pageconfig.Field
	var allowed map[string]bool
	if edit {
		fields = make([]pageconfig.Field, 0)
		for _, field := range pageconfig.FormDataFields(formConfig) {
			fields = append(fields, field.Field)
		}
		if hasPermissions {
			allowed = access.FormResponseFields(ctx, formConfig)
		} else {
			allowed = map[string]bool{"id": true}
			for _, field := range fields {
				allowed[pageconfig.ClientFieldName(field.Name)] = true
			}
		}
	} else {
		fields, allowed = detailResponseFields(ctx, page, formConfig, hasPermissions)
	}
	row := record.NormalizeFields(fields, item)
	if err := record.LoadBelongsTo(ctx, page, []gdb.Record{item}, []map[string]any{row}); err != nil {
		return nil, err
	}
	if formConfig != nil {
		projectedForm := *formConfig
		projectedForm.Fields = nil
		for _, field := range formConfig.Fields {
			if allowed[pageconfig.ClientFieldName(field.Name)] && access.CanView(ctx, field.Field) {
				projectedForm.Fields = append(projectedForm.Fields, field)
			}
		}
		record.ApplyDisplayFormValues(&projectedForm, row, record.ValueMap(item))
	}
	if err := relation.LoadValuesTx(ctx, nil, page, item, row, req.ID, allowed); err != nil {
		return nil, err
	}
	row = access.ProjectFields(row, allowed)
	if err := record.ResolveStorageFields(ctx, page, row); err != nil {
		return nil, err
	}
	if id, ok := item["id"]; ok {
		row["id"] = id.Val()
	}
	return &DetailOutput{Record: row}, nil
}

// Create 创建配置型记录。
func Create(ctx context.Context, page pageconfig.Page, req *CreateInput) (*CreateOutput, error) {
	ctx = upload.WithUploadResource(ctx, page.Key())
	if err := requirePageCapability(page, "Create"); err != nil {
		return nil, err
	}
	ctx = access.WithFieldAuthorization(ctx)
	if err := access.CheckFormFieldInput(ctx, page.Form(), map[string]any(*req)); err != nil {
		return nil, err
	}
	model, err := source.PageModel(ctx, page)
	if err != nil {
		return nil, err
	}

	var id int64
	var savingResult *pageconfig.FormResult
	var savedResult *pageconfig.FormResult
	var committedData pageconfig.ModelData
	err = model.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		submittedData := form.ClientFormData(page.Form(), map[string]any(*req))
		form.NormalizeSubmittedData(ctx, page, submittedData)
		if err := form.RunSubmittedHook(ctx, tx, page, submittedData); err != nil {
			return err
		}
		if err := form.ValidateFormDataTx(ctx, tx, page, page.Form(), map[string]any(submittedData), 0); err != nil {
			return err
		}
		var err error
		savingResult, err = form.RunSavingHook(ctx, tx, page, submittedData)
		if err != nil {
			return err
		}
		data, err := form.AllowedFormData(ctx, page, map[string]any(submittedData))
		if err != nil {
			return err
		}
		id, err = model.TX(tx).Data(data).InsertAndGetId()
		if err != nil {
			return err
		}
		if _, err := relation.SaveHasMany(ctx, tx, page, int(id), map[string]any(submittedData)); err != nil {
			return err
		}
		if _, err := relation.SaveHasOne(ctx, tx, page, int(id), map[string]any(submittedData)); err != nil {
			return err
		}
		modelData := pageconfig.ModelData(data)
		modelData.Set("id", int(id))
		committedData = modelData
		savedResult, err = form.RunSavedHook(ctx, tx, page, modelData)
		return err
	})
	if err != nil {
		return nil, err
	}
	committedResult, err := form.RunCommittedHook(ctx, page, committedData)
	if err != nil {
		// 主事务已提交，不能再以保存失败响应引导重复提交。
		logservice.Default().Errorf(ctx, "adminx committed hook failed: resource=%s error=%v", page.Key(), err)
		committedResult = &pageconfig.FormResult{Message: "数据已保存，后续处理异常，请联系管理员"}
	}
	return &CreateOutput{ID: int(id), FormResult: form.MergeFormResults(savingResult, savedResult, committedResult)}, nil
}

// Update 更新配置型记录。
func Update(ctx context.Context, page pageconfig.Page, req *UpdateInput, id int) (*UpdateOutput, error) {
	return updateRecord(ctx, page, req, id, false)
}

func updateRecord(ctx context.Context, page pageconfig.Page, req *UpdateInput, id int, inline bool) (*UpdateOutput, error) {
	var locks map[string]any
	ctx = upload.WithUploadResource(ctx, page.Key())
	if err := requirePageCapability(page, "Update"); err != nil {
		return nil, err
	}
	ctx = access.WithFieldAuthorization(ctx)
	if err := access.CheckFormFieldInput(ctx, page.Form(), map[string]any(*req)); err != nil {
		return nil, err
	}
	model, err := source.PageModel(ctx, page)
	if err != nil {
		return nil, err
	}

	var savingResult *pageconfig.FormResult
	var savedResult *pageconfig.FormResult
	var committedData pageconfig.ModelData
	err = model.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if id <= 0 {
			return exception.Error("缺少有效记录ID")
		}
		item, err := model.Clone().TX(tx).WherePri(id).LockUpdate().One()
		if err != nil {
			return err
		}
		if len(item) == 0 {
			return exception.Error("记录不存在或无权操作")
		}
		configured := page.Form()
		patch := form.ClientFormData(configured, map[string]any(*req))
		form.NormalizeSubmittedData(ctx, page, patch)
		input, err := updateFormInput(ctx, tx, page, item, id, patch)
		if err != nil {
			return err
		}
		submittedData := form.ClientFormData(configured, input)
		submittedData.Set("id", id)
		form.NormalizeSubmittedData(ctx, page, submittedData)
		var hooks *pageconfig.Hooks
		if hookPage, ok := page.(pageconfig.HookPage); ok {
			hooks = hookPage.Hooks()
		}
		writeInput := map[string]any(patch)
		if hooks != nil && hooks.SubmittedHook != nil {
			baseline, err := snapshotUpdateData(submittedData)
			if err != nil {
				return err
			}
			if err := form.RunSubmittedHook(ctx, tx, page, submittedData); err != nil {
				return err
			}
			writeInput, err = updateWriteData(configured, baseline, submittedData, writeInput)
			if err != nil {
				return err
			}
		}
		// Validators and Saving hooks may modify data. Snapshot only when they exist.
		trackChanges := (configured != nil && len(configured.Validators) > 0) || (hooks != nil && hooks.SavingHook != nil)
		var baseline map[string]json.RawMessage
		if trackChanges {
			baseline, err = snapshotUpdateData(submittedData)
			if err != nil {
				return err
			}
		}
		if err := form.ValidateFormDataTx(ctx, tx, page, configured, submittedData, id, writeInput); err != nil {
			return err
		}
		savingResult, err = form.RunSavingHook(ctx, tx, page, submittedData)
		if err != nil {
			return err
		}
		if trackChanges {
			writeInput, err = updateWriteData(configured, baseline, submittedData, writeInput)
			if err != nil {
				return err
			}
		}
		data, err := form.AllowedFormData(ctx, page, writeInput)
		if err != nil {
			return err
		}
		data = form.ChangedColumns(data, item, pageconfig.FormDataFields(configured))
		updateModel, err := form.ApplyOptimisticLocks(ctx, page, model.TX(tx).WherePri(id), submittedData)
		if err != nil {
			return err
		}
		hasLock := form.HasOptimisticLockField(configured)
		var affected int64
		if len(data) > 0 {
			if err := form.AdvanceUpdatedAtLock(configured, item, data); err != nil {
				return err
			}
			result, err := updateModel.Data(data).Update()
			if err != nil {
				return err
			}
			if hasLock {
				affected, err = result.RowsAffected()
				if err != nil {
					return err
				}
			}
		}
		if hasLock && affected == 0 {
			matched, err := form.OptimisticLockStillMatches(ctx, tx, page, id, submittedData)
			if err != nil {
				return err
			}
			if !matched {
				return exception.Error("数据已被其他人修改，请刷新后重试")
			}
		}
		if inline && hasLock {
			locks = make(map[string]any)
			for _, field := range configured.Fields {
				if token, ok := data[pageconfig.FieldColumn(field.Field)]; ok && field.OptimisticLockValue {
					locks[pageconfig.ClientFieldName(field.Name)] = token
				}
			}
		}
		if !inline {
			manyChanged, err := relation.SaveHasMany(ctx, tx, page, id, writeInput)
			if err != nil {
				return err
			}
			oneChanged, err := relation.SaveHasOne(ctx, tx, page, id, writeInput)
			if err != nil {
				return err
			}
			// The parent row is still locked. Only actual relation writes advance
			// a declared updated_at token, even when no scalar column changed.
			if len(data) == 0 && (manyChanged || oneChanged) {
				if err := form.AdvanceUpdatedAtLock(configured, item, data); err != nil {
					return err
				}
				if len(data) > 0 {
					result, err := updateModel.Data(data).Update()
					if err != nil {
						return err
					}
					affected, err := result.RowsAffected()
					if err != nil {
						return err
					}
					if affected == 0 {
						return exception.Error("数据已被其他人修改，请刷新后重试")
					}
				}
			}
		}
		modelData := pageconfig.ModelData(data)
		modelData.Set("id", id)
		committedData = modelData
		savedResult, err = form.RunSavedHook(ctx, tx, page, modelData)
		return err
	})
	if err != nil {
		return nil, err
	}
	committedResult, err := form.RunCommittedHook(ctx, page, committedData)
	if err != nil {
		// 主事务已提交，不能再以保存失败响应引导重复提交。
		logservice.Default().Errorf(ctx, "adminx committed hook failed: resource=%s error=%v", page.Key(), err)
		committedResult = &pageconfig.FormResult{Message: "数据已保存，后续处理异常，请联系管理员"}
	}
	return &UpdateOutput{FormResult: form.MergeFormResults(savingResult, savedResult, committedResult), Locks: locks}, nil
}

// InlineUpdate 使用常规事务更新流程，并保持与完整表单相同的校验策略。
func InlineUpdate(ctx context.Context, page pageconfig.Page, req *InlineUpdateInput) (*InlineUpdateOutput, error) {
	if err := requirePageCapability(page, "Update"); err != nil {
		return nil, err
	}
	if req.ID <= 0 {
		return nil, exception.Error("缺少记录ID")
	}
	column := pageconfig.EditableGridColumn(page, req.Field)
	if column == nil {
		return nil, exception.Error("字段不允许在列表页编辑")
	}
	field := pageconfig.InlineFormField(page.Form(), column)
	if field == nil {
		return nil, exception.Error("行内编辑字段未在表单中声明或不允许编辑")
	}
	ctx = access.WithFieldAuthorization(ctx)
	if !access.CanEditGridField(ctx, page.Form(), column) ||
		!access.GridColumnAllowed(ctx, access.GridPermissionFields(page.Grid()), column, true) {
		return nil, access.FieldForbidden()
	}
	input := UpdateInput{pageconfig.ClientFieldName(field.Name): req.Value}
	for _, lock := range page.Form().Fields {
		if !lock.OptimisticLockValue {
			continue
		}
		if value, ok := form.InputFieldValue(lock, req.Locks); ok {
			input[pageconfig.ClientFieldName(lock.Name)] = value
		}
	}
	return updateRecord(ctx, page, &input, req.ID, true)
}

// updateFormInput supplies current values for validation and hooks, not for writing.
func updateFormInput(ctx context.Context, tx gdb.TX, page pageconfig.Page, item gdb.Record, id int, patch map[string]any) (map[string]any, error) {
	input := map[string]any{}
	configured := page.Form()
	if configured != nil {
		needsContext := len(configured.Validators) > 0
		if hookPage, ok := page.(pageconfig.HookPage); ok {
			if hooks := hookPage.Hooks(); hooks != nil {
				needsContext = needsContext || hooks.SubmittedHook != nil || hooks.SavingHook != nil
			}
		}
		ignored := pageconfig.IgnoredFormFields(configured)
		relations := map[string]bool{}
		for _, field := range pageconfig.FormDataFields(configured) {
			name := pageconfig.ClientFieldName(field.Name)
			column := pageconfig.FieldColumn(field.Field)
			if field.OptimisticLockValue || field.Disabled || field.Readonly || pageconfig.IsDisplayOnlyField(field.Field) ||
				ignored[name] || ignored[field.Name] || ignored[column] || !access.CanWrite(ctx, field.Field) {
				continue
			}
			if _, submitted := form.InputFieldValue(field, patch); submitted {
				continue
			}
			if pageconfig.IsRelationalField(field.Field) {
				if field.Required || needsContext {
					relations[name] = true
				}
				continue
			}
			if value, ok := item[column]; ok {
				input[name] = value.Val()
			}
			// Decode database JSON for the same nested validation/hook representation as the form.
			switch field.Type {
			case pageconfig.FormFieldEmbeds, pageconfig.FormFieldTable, pageconfig.FormFieldHasOne,
				pageconfig.FormFieldHasMany, pageconfig.FormFieldKeyValue, pageconfig.FormFieldList,
				pageconfig.FormFieldFiles, pageconfig.FormFieldImages, pageconfig.FormFieldTransfer:
				if text, ok := input[name].(string); ok && strings.TrimSpace(text) != "" {
					var value any
					if err := json.Unmarshal([]byte(text), &value); err == nil {
						input[name] = value
					}
				}
			}
		}
		if len(relations) > 0 {
			if err := relation.LoadValuesTx(ctx, tx, page, item, input, id, relations); err != nil {
				return nil, err
			}
		}
	}
	for key, value := range patch {
		input[key] = value
	}
	return input, nil
}

// RestoreRecord 仅恢复当前读写范围内仍处于删除状态的主记录。
func RestoreRecord(ctx context.Context, page pageconfig.Page, id int) (*UpdateOutput, error) {
	ctx = access.WithFieldAuthorization(ctx)
	if !access.CanRestore(ctx, page) {
		return nil, exception.Error("无权恢复该记录", 403)
	}
	err := mutateDeletedRecord(ctx, page, id, func(target *gdb.Model, field query.DeleteField) (sql.Result, error) {
		return target.Data(gdb.Map{field.Name: field.ActiveValue}).Update()
	})
	if err != nil {
		return nil, err
	}
	return &UpdateOutput{}, nil
}

// ForceDeleteRecord 物理删除已进入回收站的单条记录。
func ForceDeleteRecord(ctx context.Context, page pageconfig.Page, id int) (*DeleteOutput, error) {
	ctx = access.WithFieldAuthorization(ctx)
	if !access.CanForceDelete(ctx, page) {
		return nil, exception.Error("无权彻底删除该记录", 403)
	}
	err := mutateDeletedRecord(ctx, page, id, func(target *gdb.Model, _ query.DeleteField) (sql.Result, error) {
		return target.Delete()
	})
	if err != nil {
		return nil, err
	}
	return &DeleteOutput{}, nil
}

// 恢复和彻底删除共用主表锁、读写范围和删除标记校验。
func mutateDeletedRecord(ctx context.Context, page pageconfig.Page, id int, apply func(*gdb.Model, query.DeleteField) (sql.Result, error)) error {
	if id <= 0 {
		return exception.Error("记录 ID 无效")
	}
	read, readField, err := query.NewListModel(ctx, page, "deleted")
	if err != nil {
		return err
	}
	write, err := source.PageModel(ctx, page)
	if err != nil {
		return err
	}
	dao := source.PageDAO(page)
	writeSource := pageconfig.QuerySource{DAO: dao}
	writeDB, err := source.TrashDatabase(page, writeSource)
	if err != nil {
		return err
	}
	writeTable := writeSource.TableName(page)
	field, err := query.ResolveDeleteField(ctx, writeDB, write, writeTable)
	if err != nil {
		return err
	}
	sameDB := readField.SameDatabase(field)
	return write.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 先锁写 DAO 的实际记录，不能依赖读模型中的视图、关联或派生表加锁。
		locked, err := write.Clone().TX(tx).Unscoped().WherePri(id).Fields(field.Name).LockUpdate().One()
		if err != nil {
			return err
		}
		current := locked[field.Name]
		if !field.IsDeleted(current) {
			return exception.Error("记录不存在或已恢复")
		}
		target := read.Where(pageconfig.QueryMainColumnName(page, "id"), id)
		if sameDB {
			target = target.TX(tx).LockUpdate()
		}
		row, err := target.Fields(pageconfig.QueryMainColumnName(page, readField.Name) + " AS " + query.DeleteAlias).One()
		if err != nil {
			return err
		}
		stamp := row[query.DeleteAlias]
		if !readField.IsDeleted(stamp) {
			return exception.Error("记录不存在或已恢复")
		}
		// 条件更新同时校验写范围和原删除值，删除值已变化时不再恢复。
		targetWrite := write.TX(tx).Unscoped().WherePri(id).Where(field.Name, stamp.Val())
		result, err := apply(targetWrite, field)
		if err != nil {
			return err
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if affected != 1 {
			return exception.Error("记录不存在或已恢复")
		}
		return nil
	})
}

// DeleteRecord 删除配置型记录。
func DeleteRecord(ctx context.Context, page pageconfig.Page, req *DeleteInput) (*DeleteOutput, error) {
	if err := requirePageCapability(page, "delete"); err != nil {
		return nil, err
	}
	model, err := source.PageModel(ctx, page)
	if err != nil {
		return nil, err
	}
	err = model.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if err := source.RequireWritableRecords(ctx, tx, model, []int{req.ID}); err != nil {
			return err
		}
		if err := form.RunDeletingHook(ctx, tx, page, req.ID); err != nil {
			return err
		}
		if _, err := model.TX(tx).WherePri(req.ID).Delete(); err != nil {
			return err
		}
		return form.RunDeletedHook(ctx, tx, page, req.ID)
	})
	if err != nil {
		return nil, err
	}
	return &DeleteOutput{}, nil
}

// BatchDeleteRecord 批量删除配置型记录。
func BatchDeleteRecord(ctx context.Context, page pageconfig.Page, req *BatchDeleteInput) (*BatchDeleteOutput, error) {
	if err := requirePageCapability(page, "batchDelete"); err != nil {
		return nil, err
	}
	model, err := source.PageModel(ctx, page)
	if err != nil {
		return nil, err
	}
	if len(req.IDs) == 0 {
		return nil, exception.Error("请选择要删除的记录")
	}
	if len(req.IDs) > source.ConfiguredLimit(ctx, "adminx.maxBatchDelete", 500) {
		return nil, exception.Error("批量删除记录数量超过限制")
	}
	ids := make([]int, 0, len(req.IDs))
	seen := make(map[int]bool, len(req.IDs))
	for _, id := range req.IDs {
		if !seen[id] {
			ids = append(ids, id)
			seen[id] = true
		}
	}
	err = model.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if err := source.RequireWritableRecords(ctx, tx, model, ids); err != nil {
			return err
		}
		for _, id := range ids {
			if err := form.RunDeletingHook(ctx, tx, page, id); err != nil {
				return err
			}
		}
		if _, err := model.TX(tx).WherePri(ids).Delete(); err != nil {
			return err
		}
		for _, id := range ids {
			if err := form.RunDeletedHook(ctx, tx, page, id); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &BatchDeleteOutput{}, nil
}

// ExportData 导出配置型数据。
func ExportData(ctx context.Context, page pageconfig.Page, req *ListInput) (*ExportDataOutput, error) {
	if err := requirePageCapability(page, "export"); err != nil {
		return nil, err
	}
	return export.Data(ctx, page, req)
}

// ExportCustomData 调用页面自定义导出或流式导出。
func ExportCustomData(ctx context.Context, page pageconfig.Page, req *ListInput) (*pageconfig.ExportResult, bool, error) {
	if err := requirePageCapability(page, "export"); err != nil {
		return nil, false, err
	}
	return export.CustomData(ctx, page, req)
}
