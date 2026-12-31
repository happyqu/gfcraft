package fields

import (
	"fmt"
	"regexp"
)

// Business field names are used verbatim across AdminX. Dots are path
// separators, and leading underscores are reserved for internal fields.
var fieldNamePattern = regexp.MustCompile(`^[a-z][a-z0-9]*(_[a-z0-9]+)*(\.([a-z][a-z0-9]*(_[a-z0-9]+)*|[0-9]+))*$`)
var dividerNamePattern = regexp.MustCompile(`^__divider_[0-9]+$`)

// ValidFieldName checks a business field name (not an internal divider).
func ValidFieldName(name string) bool {
	return fieldNamePattern.MatchString(name)
}

// RequireFieldName reports a developer configuration error at declaration time.
func RequireFieldName(names ...string) {
	for _, name := range names {
		if !ValidFieldName(name) && !dividerNamePattern.MatchString(name) {
			panic(fmt.Sprintf("adminx: invalid field name %q; use snake_case", name))
		}
	}
}
