package transport

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/gconv"

	"github.com/happyqu/gfcraft/adminx/internal/access"
	engine "github.com/happyqu/gfcraft/adminx/internal/engine"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	"github.com/happyqu/gfcraft/adminx/internal/schema"
	"github.com/happyqu/gfcraft/adminx/internal/upload"
	"github.com/happyqu/gfcraft/handler"
	"github.com/happyqu/gfcraft/internal/module/system/admin/middleware"
	"github.com/happyqu/gfcraft/internal/module/system/admin/rbac"
	"github.com/happyqu/gfcraft/utils/exception"
)

type schemaRes struct {
	Schema schema.Schema `json:"schema"`
}

type actionReq struct {
	Scope   string         `json:"scope"`
	ID      int            `json:"id"`
	IDs     []int          `json:"ids"`
	Payload map[string]any `json:"payload"`
	Filters map[string]any `json:"filters"`
}

type actionRes struct {
	*pageconfig.ActionResult
}

// PageRoute 描述配置型页面的挂载路径。
type PageRoute struct {
	Path string
	Page pageconfig.Page
}

// FormPageRoute 描述纯表单页面的挂载路径。
type FormPageRoute struct {
	Path string
	Page pageconfig.AdminFormPage
}

// Route 创建一个配置型页面路由定义。
func Route(path string, page pageconfig.Page) PageRoute {
	return PageRoute{Path: path, Page: page}
}

// FormRoute 创建一个纯表单页面路由定义。
func FormRoute(path string, page pageconfig.AdminFormPage) FormPageRoute {
	return FormPageRoute{Path: path, Page: page}
}

// Mount 将配置型页面挂载到当前资源路由组。
func Mount(group *ghttp.RouterGroup, page pageconfig.Page) {
	rbac.Resource(group, "/", page.Permission(), func(r *rbac.ResourceRouter) {
		r.Query("/schema", handler.WrapEmpty(func(ctx context.Context) (*schemaRes, error) {
			return getSchema(ctx, page)
		}))
		r.Query("/list", func(request *ghttp.Request) {
			res, err := engine.GetList(request.Context(), page, newListReq(request))
			if err != nil {
				handler.WriteError(request, err)
				return
			}
			handler.Success("OK", res, request)
		})
		r.Query("/options/{field}", func(request *ghttp.Request) {
			res, err := engine.GetOptions(request.Context(), page, request.Get("field").String(), request.GetMap())
			if err != nil {
				handler.WriteError(request, err)
				return
			}
			handler.Success("OK", res, request)
		})
		r.Attachment("/upload", func(request *ghttp.Request) {
			res, err := upload.UploadForResource(request, page.Key())
			if err != nil {
				handler.WriteError(request, err)
				return
			}
			handler.Success("OK", res, request)
		})
		if grid := page.Grid(); grid != nil && grid.TrashEnabled && grid.ForceDeleteEnabled {
			r.DELETE("/{id}/force-delete", rbac.ActionDelete, handler.Wrap(func(ctx context.Context, req *engine.DeleteInput) (*engine.DeleteOutput, error) {
				return engine.ForceDeleteRecord(ctx, page, req.ID)
			}))
		}
		if grid := page.Grid(); grid != nil && grid.TrashEnabled && grid.RestoreEnabled {
			// 恢复可配置独立角色，具体规则由 RestoreRecord 和 Schema 共用。
			group.Group("/", func(routes *ghttp.RouterGroup) {
				routes.Middleware(middleware.LoginRequired)
				routes.Middleware(middleware.OperationLog(page.Permission(), "restore"))
				routes.PUT("/{id}/restore", handler.Wrap(func(ctx context.Context, req *engine.DetailInput) (*engine.UpdateOutput, error) {
					return engine.RestoreRecord(ctx, page, req.ID)
				}))
			})
		}
		r.PUT("/{id}/inline", rbac.ActionUpdate, func(request *ghttp.Request) {
			var req engine.InlineUpdateInput
			if err := request.Parse(&req); err != nil {
				handler.WriteError(request, err)
				return
			}
			req.ID = request.Get("id").Int()
			res, err := engine.InlineUpdate(request.Context(), page, &req)
			if err != nil {
				handler.WriteError(request, err)
				return
			}
			handler.Success("OK", res, request)
		})
		r.Query("/{id}/edit", handler.Wrap(func(ctx context.Context, req *engine.DetailInput) (*engine.DetailOutput, error) {
			return engine.GetEditDetail(ctx, page, req)
		}))
		r.Query("/{id}", handler.Wrap(func(ctx context.Context, req *engine.DetailInput) (*engine.DetailOutput, error) {
			return engine.GetDetail(ctx, page, req)
		}))
		r.Create("", func(request *ghttp.Request) {
			req := engine.CreateInput(request.GetMap())
			res, err := engine.Create(request.Context(), page, &req)
			if err != nil {
				handler.WriteError(request, err)
				return
			}
			handler.Success("OK", res, request)
		})
		r.PUT("/{id}", rbac.ActionUpdate, func(request *ghttp.Request) {
			req := engine.UpdateInput(request.GetMap())
			res, err := engine.Update(request.Context(), page, &req, request.Get("id").Int())
			if err != nil {
				handler.WriteError(request, err)
				return
			}
			handler.Success("OK", res, request)
		})
		r.POST("/batch-delete", rbac.ActionDelete, handler.Wrap(func(ctx context.Context, req *engine.BatchDeleteInput) (*engine.BatchDeleteOutput, error) {
			return engine.BatchDeleteRecord(ctx, page, req)
		}))
		r.DELETE("/{id}", rbac.ActionDelete, handler.Wrap(func(ctx context.Context, req *engine.DeleteInput) (*engine.DeleteOutput, error) {
			return engine.DeleteRecord(ctx, page, req)
		}))
		r.Export("/export", func(request *ghttp.Request) {
			req := newListReq(request)
			customRes, handled, err := engine.ExportCustomData(request.Context(), page, req)
			if err != nil {
				handler.WriteError(request, err)
				return
			}
			if handled {
				if err := writeExportResult(request, customRes); err != nil {
					handler.WriteError(request, err)
				}
				return
			}

			res, err := engine.ExportData(request.Context(), page, req)
			if err != nil {
				handler.WriteError(request, err)
				return
			}
			handler.Success("OK", res, request)
		})
		registerActionRoutes(group, page)
	})
}

// MountRoutes 按显式 path 批量挂载配置型页面。
func MountRoutes(root *ghttp.RouterGroup, routes ...PageRoute) {
	for _, route := range routes {
		route := route
		root.Group(mountPath(route.Path), func(group *ghttp.RouterGroup) {
			Mount(group, route.Page)
		})
	}
}

// MountForm 将纯表单页面挂载到当前资源路由组。
func MountForm(group *ghttp.RouterGroup, page pageconfig.AdminFormPage) {
	rbac.Resource(group, "/", page.Permission(), func(r *rbac.ResourceRouter) {
		r.Query("/schema", handler.WrapEmpty(func(ctx context.Context) (*formPageSchemaRes, error) {
			return getFormPageSchema(ctx, page)
		}))
		r.Query("/value", handler.WrapEmpty(func(ctx context.Context) (*formValueRes, error) {
			return getFormValue(ctx, page)
		}))
		r.Query("/options/{field}", func(request *ghttp.Request) {
			res, err := getFormOptions(request.Context(), page, request.Get("field").String(), request.GetMap())
			if err != nil {
				handler.WriteError(request, err)
				return
			}
			handler.Success("OK", res, request)
		})
		r.Attachment("/upload", func(request *ghttp.Request) {
			res, err := upload.UploadForResource(request, page.Key())
			if err != nil {
				handler.WriteError(request, err)
				return
			}
			handler.Success("OK", res, request)
		})
		r.POST("/submit", rbac.ActionUpdate, func(request *ghttp.Request) {
			req := formRequestMap(request)
			res, err := submitForm(request.Context(), page, &req)
			if err != nil {
				handler.WriteError(request, err)
				return
			}
			handler.Success("OK", res, request)
		})
	})
}

// MountFormRoutes 按显式 path 批量挂载纯表单页面。
func MountFormRoutes(root *ghttp.RouterGroup, routes ...FormPageRoute) {
	for _, route := range routes {
		route := route
		root.Group(mountPath(route.Path), func(group *ghttp.RouterGroup) {
			MountForm(group, route.Page)
		})
	}
}

// MountPages 按页面 Key 的资源名批量挂载配置型页面。
func MountPages(root *ghttp.RouterGroup, pages ...pageconfig.Page) {
	for _, page := range pages {
		resource := resourceName(page.Key())
		root.Group("/"+resource, func(group *ghttp.RouterGroup) {
			Mount(group, page)
		})
	}
}

func getSchema(ctx context.Context, page pageconfig.Page) (*schemaRes, error) {
	return &schemaRes{Schema: schema.BuildRequestSchema(ctx, page)}, nil
}

func registerActionRoutes(group *ghttp.RouterGroup, page pageconfig.Page) {
	var registered []*pageconfig.Action
	grid := page.Grid()
	if grid != nil {
		registered = append(registered, grid.RowActions...)
		registered = append(registered, grid.BatchActions...)
	}

	if actionPage, ok := page.(pageconfig.ActionPage); ok {
		actions := actionPage.Actions()
		if actions != nil {
			registered = append(registered, actions.PageActions...)
			registered = append(registered, actions.RowActions...)
			registered = append(registered, actions.BatchActions...)
		}
	}
	mountActions(group, page.Key(), page.Permission(), registered, page)
}

// Action routes are keyed by name, not scope. Reject ambiguous configuration
// before the HTTP server starts instead of relying on router registration order.
func validateActionRoutes(actions []*pageconfig.Action) {
	if err := pageconfig.ValidateActionRoutes(actions); err != nil {
		panic(err)
	}
}

func mountActions(root *ghttp.RouterGroup, resource, permissionPrefix string, actions []*pageconfig.Action, page pageconfig.Page) {
	validateActionRoutes(actions)
	for _, action := range actions {
		rule := action.AccessFor(permissionPrefix)
		auditAction := action.Name
		if permissionPrefix != "" && permissionPrefix != pageconfig.GlobalActionPermissionPrefix && len(rule.Roles) == 0 {
			if suffix, ok := strings.CutPrefix(rule.Permission, permissionPrefix+":"); ok {
				auditAction = suffix
			}
		}
		root.Group("/", func(group *ghttp.RouterGroup) {
			group.Middleware(middleware.LoginRequired)
			group.Middleware(func(request *ghttp.Request) {
				if !access.ActionAllowed(request.Context(), action, permissionPrefix) {
					handler.WriteError(request, exception.Error("无权限执行该操作", 403))
					return
				}
				request.Middleware.Next()
			})
			group.Middleware(middleware.OperationLog(permissionPrefix, auditAction))
			group.POST("/action/"+action.Name, actionHandler(resource, action, page))
			group.POST("/action/"+action.Name+"/upload", func(request *ghttp.Request) {
				res, err := upload.UploadForResource(request, resource)
				if err != nil {
					handler.WriteError(request, err)
					return
				}
				handler.Success("OK", res, request)
			})
		})
	}
}

func actionHandler(resource string, action *pageconfig.Action, page pageconfig.Page) ghttp.HandlerFunc {
	return func(request *ghttp.Request) {
		var req actionReq
		if err := request.Parse(&req); err != nil {
			handler.WriteError(request, err)
			return
		}
		result, err := engine.ExecutePageAction(request.Context(), page, action, pageconfig.ActionRequest{
			Resource: resource,
			Scope:    req.Scope,
			ID:       req.ID,
			IDs:      req.IDs,
			Payload:  req.Payload,
			Filters:  req.Filters,
			Request:  request,
		})
		if err != nil {
			handler.WriteError(request, err)
			return
		}
		handler.Success("OK", &actionRes{ActionResult: result}, request)
	}
}

func requestIDs(request *ghttp.Request) []int {
	ids := make([]int, 0)
	for _, part := range strings.Split(request.Get("ids").String(), ",") {
		id := gconv.Int(strings.TrimSpace(part))
		if id > 0 {
			ids = append(ids, id)
		}
	}
	return ids
}

func newListReq(request *ghttp.Request) *engine.ListInput {
	trashMode := request.Get("trashMode").String()
	params := request.GetMap()
	delete(params, "trashMode")
	return &engine.ListInput{
		TrashMode: trashMode,
		Page:      request.Get("page").Int(),
		PageSize:  request.Get("pageSize").Int(),
		SortBy:    request.Get("sortBy").String(),
		SortDir:   request.Get("sortDir").String(),
		IDs:       requestIDs(request),
		Filters:   params,
		Columns:   strings.Split(request.Get("columns").String(), ","),
	}
}

func resourceName(key string) string {
	parts := strings.Split(key, ":")
	if len(parts) == 0 {
		return key
	}
	return strings.TrimSpace(parts[len(parts)-1])
}

func mountPath(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return "/"
	}
	if strings.HasPrefix(path, "/") {
		return path
	}
	return "/" + path
}
