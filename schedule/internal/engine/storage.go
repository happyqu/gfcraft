package engine

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"

	"github.com/happyqu/gfcraft/internal/dao"
	"github.com/happyqu/gfcraft/internal/model/do"
)

func (s *Scheduler) SyncKnownTasks(ctx context.Context) error {
	for _, task := range s.Tasks() {
		cfg := applyYamlTaskConfig(ctx, configFromTask(task))
		stored, err := ensureTaskConfig(ctx, cfg)
		if err != nil {
			return err
		}
		name := firstNonEmpty(cfg.Name, stored.Name)
		group := firstNonEmpty(cfg.Group, stored.Group)
		if stored.Name == name && stored.Group == group && stored.Remark == cfg.Remark {
			continue
		}
		metadata := do.SysScheduleTask{Name: name, GroupName: group, Remark: cfg.Remark}
		if _, err := dao.SysScheduleTask.Ctx(ctx).Where("code", stored.Code).Data(metadata).Update(); err != nil {
			return err
		}
	}
	return nil
}

func (s *Scheduler) LoadTaskConfigs(ctx context.Context) (map[string]taskConfig, error) {
	return loadTaskConfigs(dao.SysScheduleTask.Ctx(ctx))
}

func loadTaskConfigs(model *gdb.Model) (map[string]taskConfig, error) {
	result := map[string]taskConfig{}
	// 配置、代次和次数一次读取，避免将旧配置与新代次配对。
	rows, err := model.
		Fields("code,name,group_name,cron,enabled,mode,times,no_overlap,single_node,max_runtime_seconds,run_window_start,run_window_end,envs,remark,limited_run_generation,limited_run_count").
		All()
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		code := row["code"].String()
		result[code] = taskConfig{
			Code:                 code,
			Name:                 row["name"].String(),
			Group:                row["group_name"].String(),
			Cron:                 row["cron"].String(),
			Enabled:              row["enabled"].Int() == 1,
			Mode:                 row["mode"].String(),
			Times:                row["times"].Int(),
			NoOverlap:            row["no_overlap"].Int() == 1,
			SingleNode:           row["single_node"].Int() == 1,
			MaxRuntimeSeconds:    row["max_runtime_seconds"].Int(),
			RunWindowStart:       row["run_window_start"].String(),
			RunWindowEnd:         row["run_window_end"].String(),
			Envs:                 row["envs"].String(),
			Remark:               row["remark"].String(),
			LimitedRunGeneration: row["limited_run_generation"].Uint64(),
			LimitedRunCount:      row["limited_run_count"].Int(),
		}
	}
	return result, nil
}

func configFromTask(task Task) taskConfig {
	cfg := taskConfig{
		Code:              task.Code,
		Name:              task.Name,
		Group:             task.Group,
		Cron:              task.Cron,
		Enabled:           task.Enabled,
		Mode:              task.Mode,
		Times:             task.Times,
		NoOverlap:         task.NoOverlap,
		SingleNode:        task.SingleNode,
		MaxRuntimeSeconds: int(task.MaxRuntime.Seconds()),
		Remark:            task.Remark,
	}
	if task.RunWindow != nil {
		cfg.RunWindowStart = task.RunWindow.Start
		cfg.RunWindowEnd = task.RunWindow.End
	}
	if len(task.Envs) > 0 {
		cfg.Envs = strings.Join(task.Envs, ",")
	}
	return cfg
}

func applyTaskConfig(task Task, cfg taskConfig) Task {
	task.Name = firstNonEmpty(cfg.Name, task.Name)
	task.Group = firstNonEmpty(cfg.Group, task.Group)
	task.Cron = firstNonEmpty(cfg.Cron, task.Cron)
	task.Enabled = cfg.Enabled
	task.Mode = firstNonEmpty(cfg.Mode, task.Mode)
	task.Times = cfg.Times
	task.NoOverlap = cfg.NoOverlap
	task.SingleNode = cfg.SingleNode
	if cfg.MaxRuntimeSeconds > 0 {
		task.MaxRuntime = time.Duration(cfg.MaxRuntimeSeconds) * time.Second
	}
	if cfg.RunWindowStart != "" || cfg.RunWindowEnd != "" {
		task.RunWindow = &RunWindow{Start: cfg.RunWindowStart, End: cfg.RunWindowEnd}
	} else {
		task.RunWindow = nil
	}
	task.Envs = splitCSV(cfg.Envs)
	task.Remark = cfg.Remark
	return task
}

func applyYamlTaskConfig(ctx context.Context, cfg taskConfig) taskConfig {
	values := g.Cfg().MustGet(ctx, "schedule.tasks."+cfg.Code).Map()
	if len(values) == 0 {
		return cfg
	}
	if v, ok := values["cron"]; ok {
		cfg.Cron = gconv.String(v)
	}
	if v, ok := values["enabled"]; ok {
		cfg.Enabled = gconv.Bool(v)
	}
	if v, ok := values["mode"]; ok {
		cfg.Mode = gconv.String(v)
	}
	if v, ok := values["times"]; ok {
		cfg.Times = gconv.Int(v)
	}
	if v, ok := values["noOverlap"]; ok {
		cfg.NoOverlap = gconv.Bool(v)
	}
	if v, ok := values["singleNode"]; ok {
		cfg.SingleNode = gconv.Bool(v)
	}
	if v, ok := values["maxRuntime"]; ok {
		cfg.MaxRuntimeSeconds = gconv.Int(v)
	}
	if v, ok := values["envs"]; ok {
		cfg.Envs = normalizeEnvsValue(v)
	}
	if v, ok := values["runWindow"]; ok {
		window := gconv.Map(v)
		cfg.RunWindowStart = gconv.String(window["start"])
		cfg.RunWindowEnd = gconv.String(window["end"])
	}
	return cfg
}

func ensureTaskConfig(ctx context.Context, cfg taskConfig) (taskConfig, error) {
	data := do.SysScheduleTask{
		Code:              cfg.Code,
		Name:              cfg.Name,
		GroupName:         cfg.Group,
		Cron:              cfg.Cron,
		Enabled:           boolInt(cfg.Enabled),
		Mode:              cfg.Mode,
		Times:             cfg.Times,
		NoOverlap:         boolInt(cfg.NoOverlap),
		SingleNode:        boolInt(cfg.SingleNode),
		MaxRuntimeSeconds: cfg.MaxRuntimeSeconds,
		RunWindowStart:    cfg.RunWindowStart,
		RunWindowEnd:      cfg.RunWindowEnd,
		Envs:              cfg.Envs,
		Remark:            cfg.Remark,
		Status:            StatusIdle,
	}
	// A duplicate leaves the existing row intact, including archived tasks.
	if _, err := dao.SysScheduleTask.Ctx(ctx).Data(data).
		OnDuplicate(gdb.Map{"code": gdb.Raw("`code`")}).Save(); err != nil {
		return taskConfig{}, err
	}
	configs, err := loadTaskConfigs(dao.SysScheduleTask.Ctx(ctx).Master().Where("code", cfg.Code))
	if err != nil {
		return taskConfig{}, err
	}
	stored, ok := configs[cfg.Code]
	if !ok {
		return taskConfig{}, fmt.Errorf("任务 %q 没有可用配置，请检查已删除记录或编码冲突", cfg.Code)
	}
	return stored, nil
}

var (
	updateTaskStatus = defaultUpdateTaskStatus
	recordLog        = defaultRecordLog
	// registerMissingTask 在数据库缺少任务配置时补登记。测试可替换以免依赖数据库。
	registerMissingTask = defaultRegisterMissingTask
)

// defaultRegisterMissingTask 保留其他执行器或后台已经写入的配置。
func defaultRegisterMissingTask(ctx context.Context, task Task) (taskConfig, error) {
	return ensureTaskConfig(ctx, applyYamlTaskConfig(ctx, configFromTask(task)))
}

func defaultUpdateTaskStatus(ctx context.Context, task Task, status, message string) {
	_, err := dao.SysScheduleTask.Ctx(ctx).
		Where(dao.SysScheduleTask.Columns().Code, task.Code).
		Data(gdb.Map{
			dao.SysScheduleTask.Columns().Status:      status,
			dao.SysScheduleTask.Columns().LastStatus:  status,
			dao.SysScheduleTask.Columns().LastMessage: trimMessage(message, 500),
			dao.SysScheduleTask.Columns().LastRunAt:   gtime.Now(),
		}).
		Update()
	if err != nil {
		g.Log().Errorf(ctx, "update schedule status %s: %v", task.Code, err)
	}
}

func defaultRecordLog(ctx context.Context, task Task, trigger string, started time.Time, result runResult) {
	finished := time.Now()
	_, err := dao.SysScheduleLog.Ctx(ctx).Data(do.SysScheduleLog{
		TaskCode:    task.Code,
		TaskName:    task.Name,
		Status:      result.status,
		TriggerType: trigger,
		StartedAt:   gtime.NewFromTime(started),
		FinishedAt:  gtime.NewFromTime(finished),
		DurationMs:  int(finished.Sub(started).Milliseconds()),
		Message:     trimMessage(result.message, 500),
		Error:       result.errText,
	}).Insert()
	if err != nil {
		g.Log().Errorf(ctx, "record schedule log %s: %v", task.Code, err)
	}
}

func normalizeEnvsValue(value any) string {
	switch v := value.(type) {
	case []string:
		return strings.Join(v, ",")
	case []any:
		items := make([]string, 0, len(v))
		for _, item := range v {
			items = append(items, gconv.String(item))
		}
		return strings.Join(items, ",")
	default:
		return gconv.String(value)
	}
}

func splitCSV(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			result = append(result, part)
		}
	}
	return result
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func firstNonEmpty(value, fallback string) string {
	if strings.TrimSpace(value) != "" {
		return value
	}
	return fallback
}

func trimMessage(value string, max int) string {
	if max <= 0 {
		return ""
	}
	// 数据库字段是 varchar(max)，按字符限制长度，避免切断 UTF-8 编码。
	runes := []rune(value)
	if len(runes) > max {
		runes = runes[:max]
	}
	return string(runes)
}
