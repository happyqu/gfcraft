package page

import (
	"context"
	"fmt"
	"sync"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"github.com/happyqu/gfcraft/adminx"
)

type SiteConfigPage struct {
	adminx.BasePage
}

type siteConfigState struct {
	SiteName        string
	DisplayContent  string
	SiteSlogan      string
	Logo            string
	Theme           string
	SupportEmail    string
	MaxLoginRetries int
	Maintenance     int
	PublishAt       string
}

var (
	siteConfigMu    sync.RWMutex
	siteConfigValue = siteConfigState{
		SiteName:        "Intone Admin",
		SiteSlogan:      "让后台配置更轻一点",
		Theme:           "light",
		SupportEmail:    "support@example.com",
		MaxLoginRetries: 5,
		Maintenance:     0,
		DisplayContent:  "这是一段示例内容",
		PublishAt:       gtime.Now().Format("Y-m-d H:i:s"),
	}
)

func NewSiteConfigPage() *SiteConfigPage {
	return &SiteConfigPage{
		BasePage: adminx.NewBasePage("sys:siteConfig").WithTitle("站点配置"),
	}
}

func (p *SiteConfigPage) Form() *adminx.Form {
	form := adminx.NewForm()
	form.Text("siteName", "站点名称").
		Default("Intone Admin").
		Required().
		Help("显示在示例配置页顶部或站点标题中")
	form.Textarea("siteSlogan", "站点标语").
		Help("用于演示多行文本配置")
	form.Display("displayContent", "纯显示").
		With(func(value any) string {
			return fmt.Sprintf(`<span>这是一段只展示 %v、不提交的 HTML 内容</span>`, value)
		})
	form.Area("province", "city", "area", "地区")
	form.Date("date", "日期").Format("Y/m/d")
	form.Datetime("datetime", "时间").Format("Y/m/d H:i:s")
	form.DateRange("activeDate", "活跃日期").DateRangeFields("date_start_at", "date_end_at")
	form.DateTimeRange("activeTime", "活跃时间").DateRangeFields("time_start_at", "time_end_at")
	form.Month("month", "活跃月份").Format("Ym").Default("202612")
	form.KeyValue("json", "扩展属性").
		KeyLabel("参数名").
		ValueLabel("参数值").
		Help("可自由添加键值对")
	form.Checkbox("checkbox", "多选框").
		Options(adminx.OptionItems(
			1, "选项一",
			2, "选项二",
			3, "选项三",
		)).
		CheckAll().
		Default([]int{1, 3})
	form.Embeds("embeds", "页面设置").Fields(func(f *adminx.EmbeddedFields) {
		f.Text("title", "标题").Default("默认标题")
		f.Switch("enabled", "启用").Default(1)
		f.Color("themeColor", "主题色")
		f.Image("cover", "封面图片").Cropper(true, 16.0/9.0)
		f.Select("layout", "布局").Options([]map[string]any{
			{"label": "网格", "value": "grid"},
			{"label": "列表", "value": "list"},
		})
	})
	form.List("tags", "标签列表").
		Min(1).
		Max(10).
		Help("最少1个，最多10个标签")

	form.Table("table", "导航条目").
		Columns(func(c *adminx.TableColumns) {
			c.Text("name", "名称").Default("")
			c.Text("url", "链接").Default("")
			c.Number("sort", "排序").Default(0)
			c.Switch("visible", "显示").Default(1)
			c.Image("icon", "图标").Cropper(true, 1)
		}).Max(20)

	form.Image("logo", "站点 Logo").Removable()
	form.Images("logos", "站点 Logos").Removable().Cropper(true, 1.0/3.0)
	form.Select("theme", "主题风格").
		Options(adminx.OptionItems(
			"light", "明亮",
			"dark", "暗色",
			"green", "绿色",
		)).
		Default("light").
		Required()
	form.Email("supportEmail", "支持邮箱").
		Placeholder("support@example.com").
		Required()
	form.Number("maxLoginRetries", "登录失败上限").
		Default(5).
		Help("示例数字配置，提交后由 SubmitForm 自行处理")
	form.Switch("maintenance", "维护模式").
		ActiveValue(1).
		InactiveValue(0).
		Default(0)
	form.Transfer("transfer", "角色").
		Options(adminx.OptionItems(
			1, "管理员",
			2, "运营",
			3, "客服",
		)).
		Default([]int{1}).
		Titles("可选角色", "已选角色").
		Filterable().
		Required()
	form.Datetime("publishAt", "发布时间")
	form.Confirm("确认保存站点配置？")
	return form
}

func (p *SiteConfigPage) LoadForm(ctx context.Context) (adminx.FormData, error) {
	siteConfigMu.RLock()
	defer siteConfigMu.RUnlock()

	return adminx.FormData{
		"displayContent":  siteConfigValue.DisplayContent,
		"siteName":        siteConfigValue.SiteName,
		"siteSlogan":      siteConfigValue.SiteSlogan,
		"logo":            siteConfigValue.Logo,
		"theme":           siteConfigValue.Theme,
		"supportEmail":    siteConfigValue.SupportEmail,
		"maxLoginRetries": siteConfigValue.MaxLoginRetries,
		"maintenance":     siteConfigValue.Maintenance,
		"publishAt":       siteConfigValue.PublishAt,
	}, nil
}

func (p *SiteConfigPage) SubmitForm(ctx context.Context, data adminx.FormData) (*adminx.FormResult, error) {
	siteConfigMu.Lock()
	siteConfigValue = siteConfigState{
		DisplayContent:  siteConfigValue.DisplayContent,
		SiteName:        data.String("siteName"),
		SiteSlogan:      data.String("siteSlogan"),
		Logo:            data.String("logo"),
		Theme:           data.String("theme"),
		SupportEmail:    data.String("supportEmail"),
		MaxLoginRetries: data.Int("maxLoginRetries"),
		Maintenance:     data.Int("maintenance"),
		PublishAt:       data.String("publishAt"),
	}
	siteConfigMu.Unlock()

	g.Log().Infof(ctx, "示例站点配置已保存：%s", siteConfigValue.SiteName)
	return &adminx.FormResult{
		Message:     "站点配置保存成功",
		RefreshGrid: adminx.Bool(true),
	}, nil
}
