package engine

import (
	"time"

	"github.com/happyqu/gfcraft/schedule/consts"
	scheduletask "github.com/happyqu/gfcraft/schedule/task"
)

const (
	ModeNormal = consts.ModeNormal
	ModeOnce   = consts.ModeOnce
	ModeTimes  = consts.ModeTimes

	StatusIdle    = consts.StatusIdle
	StatusRunning = consts.StatusRunning
	StatusSuccess = consts.StatusSuccess
	StatusFailed  = consts.StatusFailed
	StatusTimeout = consts.StatusTimeout
	StatusSkipped = consts.StatusSkipped

	TriggerSchedule = consts.TriggerSchedule
	TriggerManual   = consts.TriggerManual

	WhenBusySkip = consts.WhenBusySkip
	WhenBusyWait = consts.WhenBusyWait
)

type Handler = scheduletask.Handler
type RunWindow = scheduletask.RunWindow
type Task = scheduletask.Task

type RuntimeConfig struct {
	Enabled          bool
	MaxConcurrent    int
	CriticalReserved int
	WhenBusy         string
	BusyWaitTimeout  time.Duration
}

type taskConfig struct {
	Code                 string
	Name                 string
	Group                string
	Cron                 string
	Enabled              bool
	Mode                 string
	Times                int
	NoOverlap            bool
	SingleNode           bool
	MaxRuntimeSeconds    int
	RunWindowStart       string
	RunWindowEnd         string
	Envs                 string
	Remark               string
	LimitedRunGeneration uint64
	LimitedRunCount      int
}

type runResult struct {
	status  string
	message string
	errText string
}
