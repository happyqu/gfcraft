package article

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/happyqu/gfcraft"
	"github.com/happyqu/gfcraft/adminx"
	"github.com/happyqu/gfcraft/handler"
)

const table = "demo_article"

func Register() {
	module := gfcraft.RegisterModule("article")
	module.Admin(func(group *ghttp.RouterGroup) {
		page := &articlePage{adminx.NewBasePage("article:posts").WithTable(table).WithTitle("文章")}
		adminx.MountRoutes(group, adminx.Route("/posts", page))
	})
	module.API(func(group *ghttp.RouterGroup) {
		group.GET("/latest", func(r *ghttp.Request) {
			rows, err := g.DB().Model(table).Ctx(r.Context()).Fields("id,title,body").Where("published", 1).OrderDesc("id").Limit(10).All()
			if err != nil {
				handler.FailByError(err, "读取文章失败", r)
				return
			}
			handler.Success("OK", rows, r)
		})
	})
}

type articlePage struct{ adminx.BasePage }

func (*articlePage) Grid() *adminx.Grid {
	grid := adminx.NewGrid()
	grid.Column("id", "ID").Sortable()
	grid.Column("title", "标题")
	grid.Column("published", "状态").Tag(adminx.OptionItems(0, "草稿", 1, "已发布"))
	grid.DefaultSort("id", "desc").Paginate(20)
	return grid
}

func (*articlePage) Filter() *adminx.Filter {
	filter := adminx.NewFilter()
	filter.Text("title", "标题").Like()
	return filter
}

func (*articlePage) Form() *adminx.Form {
	form := adminx.NewForm()
	form.Text("title", "标题").Required().Regex("^.{1,120}$", "标题最多 120 个字符")
	form.Textarea("body", "正文").Required()
	return form
}

func (p *articlePage) Detail() *adminx.Detail {
	return adminx.NewDetailFromGridAndForm(p.Grid(), p.Form())
}

func (*articlePage) Actions() *adminx.Actions {
	actions := adminx.NewActions().BatchDelete(false).Export(false)
	actions.Row("publish", "发布").Access(adminx.Permission("article:posts:publish")).
		VisibleWhen("published", "eq", 0).Confirm("发布后文章将公开，确认发布？").Handler(publish)
	return actions
}

func publish(ctx context.Context, req *adminx.ActionRequest) (*adminx.ActionResult, error) {
	result, err := g.DB().Model(table).Ctx(ctx).Where("id", req.ID).Where("published", 0).Data(g.Map{"published": 1}).Update()
	if err != nil {
		return nil, err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	message := "发布成功"
	if count == 0 {
		message = "文章已发布或已删除"
	}
	return &adminx.ActionResult{Message: message, RefreshGrid: true}, nil
}
