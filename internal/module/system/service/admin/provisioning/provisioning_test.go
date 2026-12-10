package provisioning

import (
	"strings"
	"testing"
)

func TestAdminValidation(t *testing.T) {
	for _, input := range [][2]string{{"", "password"}, {"ab", "password"}, {" admin", "password"}, {"a\nb", "password"}, {"admin", "short"}, {"admin", strings.Repeat("x", 101)}} {
		if ValidateAdmin(input[0], input[1]) == nil {
			t.Fatalf("accepted invalid admin: %q", input[0])
		}
	}
	if err := ValidateAdmin("admin", "long-password"); err != nil {
		t.Fatal(err)
	}
}
