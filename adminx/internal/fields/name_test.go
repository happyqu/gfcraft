package fields

import "testing"

func TestBusinessFieldNaming(t *testing.T) {
	for _, name := range []string{"id", "member_id", "member_profile.mobile_number", "items.0.product_id", "__divider_1"} {
		RequireFieldName(name)
	}
	for _, name := range []string{"memberId", "MemberId", "member__id", "member_profile.mobileNumber", "", " member_id", "member-id"} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Errorf("invalid name accepted: %q", name)
				}
			}()
			RequireFieldName(name)
		})
	}
}
