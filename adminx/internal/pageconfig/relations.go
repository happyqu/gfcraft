package pageconfig

type Relations struct {
	Items []*Relation
}

func NewRelations() *Relations {
	return &Relations{}
}

func (r *Relations) BelongsTo(name string, dao any) *Relation {
	requireFieldNames(name)
	relation := &Relation{Name: name, Dao: dao, Type: "belongs_to"}
	r.Items = append(r.Items, relation)
	return relation
}

type Relation struct {
	Name              string
	Type              string
	Dao               any
	LocalKeyValue     string
	OwnerKeyValue     string
	DisplayFieldValue string
}

func (r *Relation) LocalKey(key string) *Relation {
	r.LocalKeyValue = key
	return r
}

func (r *Relation) OwnerKey(key string) *Relation {
	r.OwnerKeyValue = key
	return r
}

func (r *Relation) Display(field string) *Relation {
	r.DisplayFieldValue = field
	return r
}
