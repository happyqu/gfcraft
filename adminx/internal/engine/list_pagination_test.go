package engine

import (
	"math"
	"testing"
)

func TestPageOutsideTotal(t *testing.T) {
	for _, tc := range []struct {
		page, size, total int
		want              bool
	}{
		{1, 20, 0, true},
		{1, 20, 1, false},
		{2, 20, 21, false},
		{2, 20, 20, true},
		{3, 20, 40, true},
		{math.MaxInt, 500, 1000, true},
	} {
		if got := pageOutsideTotal(tc.page, tc.size, tc.total); got != tc.want {
			t.Fatalf("page=%d size=%d total=%d got=%v want=%v", tc.page, tc.size, tc.total, got, tc.want)
		}
	}
}
