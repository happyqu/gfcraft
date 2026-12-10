package pageconfig

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
)

type Hooks struct {
	SubmittedHook FormDataHook
	SavingHook    FormDataResultHook
	SavedHook     ModelDataResultHook
	CommittedHook ModelDataResultHook
	DeletingHook  DeleteHook
	DeletedHook   DeleteHook
}

func NewHooks() *Hooks {
	return &Hooks{}
}

func (h *Hooks) Submitted(handler FormDataHook) *Hooks {
	h.SubmittedHook = handler
	return h
}

func (h *Hooks) Saving(handler FormDataResultHook) *Hooks {
	h.SavingHook = handler
	return h
}

func (h *Hooks) Saved(handler ModelDataResultHook) *Hooks {
	h.SavedHook = handler
	return h
}

func (h *Hooks) Committed(handler ModelDataResultHook) *Hooks {
	h.CommittedHook = handler
	return h
}

func (h *Hooks) Deleting(handler DeleteHook) *Hooks {
	h.DeletingHook = handler
	return h
}

func (h *Hooks) Deleted(handler DeleteHook) *Hooks {
	h.DeletedHook = handler
	return h
}

type FormData map[string]any

func (d FormData) Set(key string, value any) {
	d[key] = value
}

func (d FormData) Delete(key string) {
	delete(d, key)
}

func (d FormData) String(key string) string {
	value, _ := d[key].(string)
	return value
}

func (d FormData) Int(key string) int {
	return Row(d).Int(key)
}

type ModelData map[string]any

func (d ModelData) Set(key string, value any) {
	d[key] = value
}

type FormResult struct {
	Message     string `json:"message,omitempty"`
	Error       string `json:"error,omitempty"`
	Redirect    string `json:"redirect,omitempty"`
	RefreshGrid *bool  `json:"refreshGrid,omitempty"`
	RefreshRow  *bool  `json:"refreshRow,omitempty"`
	CloseModal  *bool  `json:"closeModal,omitempty"`
}

// Bool makes an explicit FormResult option; nil leaves the frontend default.
func Bool(value bool) *bool { return &value }

type FormDataHook func(ctx context.Context, tx gdb.TX, data FormData) error

type FormDataResultHook func(ctx context.Context, tx gdb.TX, data FormData) (*FormResult, error)

type ModelDataResultHook func(ctx context.Context, tx gdb.TX, data ModelData) (*FormResult, error)

type DeleteHook func(ctx context.Context, tx gdb.TX, id int) error
