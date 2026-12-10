package operationlog

import (
	"context"

	"github.com/happyqu/gfcraft/internal/dao"
	"github.com/happyqu/gfcraft/internal/model/do"
)

// CreateInput 创建操作日志输入。
type CreateInput struct {
	UserId       int
	Username     string
	Module       string
	Action       string
	ResourceType string
	ResourceId   string
	Description  string
	RequestData  string
	ResponseData string
	IpAddress    string
	UserAgent    string
	Status       int
	ErrorMsg     string
	Duration     int
}

// Create 创建操作日志。
func Create(ctx context.Context, input *CreateInput) error {
	_, err := dao.SysOperationLog().Ctx(ctx).Data(do.SysOperationLog{
		UserId:       input.UserId,
		Username:     input.Username,
		Module:       input.Module,
		Action:       input.Action,
		ResourceType: input.ResourceType,
		ResourceId:   input.ResourceId,
		Description:  input.Description,
		RequestData:  nullableJSON(input.RequestData),
		ResponseData: nullableJSON(input.ResponseData),
		IpAddress:    input.IpAddress,
		UserAgent:    input.UserAgent,
		Status:       input.Status,
		ErrorMsg:     input.ErrorMsg,
		Duration:     input.Duration,
	}).Insert()
	return err
}

func nullableJSON(data string) any {
	if data == "" {
		return nil
	}
	return data
}

// Clear 物理删除指定保留数量之前的操作日志。
func Clear(ctx context.Context, keepCount int) error {
	if keepCount <= 0 {
		keepCount = 1000
	}
	keepLogs, err := dao.SysOperationLog().Ctx(ctx).
		Fields(dao.SysOperationLog().Columns().Id).
		OrderDesc(dao.SysOperationLog().Columns().Id).
		Limit(keepCount).
		All()
	if err != nil {
		return err
	}
	if len(keepLogs) == 0 {
		return nil
	}

	minIdToKeep := keepLogs[len(keepLogs)-1][dao.SysOperationLog().Columns().Id].Uint64()
	_, err = dao.SysOperationLog().Ctx(ctx).
		WhereLT(dao.SysOperationLog().Columns().Id, minIdToKeep).
		Delete()
	if err != nil {
		return err
	}
	return nil
}
