package pageconfig

type ExternalView struct {
	Path           string
	Query          map[string]string
	Target         string
	Width          string
	Height         string
	Sandbox        string
	ReferrerPolicy string
}

func NewExternalView(path string) *ExternalView {
	return &ExternalView{
		Path:   path,
		Target: LinkTargetIframe,
	}
}

func (v *ExternalView) AddQuery(queryName, dataField string) *ExternalView {
	requireFieldNames(dataField)
	if v.Query == nil {
		v.Query = map[string]string{}
	}
	v.Query[queryName] = dataField
	return v
}

func (v *ExternalView) WithTarget(target string) *ExternalView {
	v.Target = target
	return v
}

func (v *ExternalView) WithSize(width, height string) *ExternalView {
	v.Width = width
	v.Height = height
	return v
}

func (v *ExternalView) WithSandbox(sandbox string) *ExternalView {
	v.Sandbox = sandbox
	return v
}

func (v *ExternalView) WithReferrerPolicy(policy string) *ExternalView {
	v.ReferrerPolicy = policy
	return v
}
