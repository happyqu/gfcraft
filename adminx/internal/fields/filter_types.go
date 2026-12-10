package fields

type FilterText struct{ field FilterField }
type FilterNumber struct{ field FilterField }
type FilterSelect struct{ field FilterField }
type FilterSwitch struct{ field FilterField }
type FilterDate struct{ field FilterField }
type FilterDateRange struct{ field FilterField }

func NewFilterText(field FilterField) *FilterText           { return &FilterText{field: field} }
func NewFilterNumber(field FilterField) *FilterNumber       { return &FilterNumber{field: field} }
func NewFilterSelect(field FilterField) *FilterSelect       { return &FilterSelect{field: field} }
func NewFilterSwitch(field FilterField) *FilterSwitch       { return &FilterSwitch{field: field} }
func NewFilterDate(field FilterField) *FilterDate           { return &FilterDate{field: field} }
func NewFilterDateRange(field FilterField) *FilterDateRange { return &FilterDateRange{field: field} }
