package menu

import (
	"math"
	"slices"
	"testing"
)

func TestPlanMenuOrderChanges(t *testing.T) {
	tests := []struct {
		name     string
		siblings []menuOrder
		index    int
		want     []menuOrder
	}{
		{
			name:     "有间隔时只修改拖动行",
			siblings: []menuOrder{{2, 80}, {1, 100}, {3, 20}, {4, 5}},
			index:    1,
			want:     []menuOrder{{1, 79}},
		},
		{
			name:     "同分时保留后续未参与移动的菜单",
			siblings: []menuOrder{{2, 0}, {1, 0}, {3, 0}, {4, 0}},
			index:    1,
			want:     []menuOrder{{2, 1}},
		},
		{
			name:     "达到列上限时向后腾出空间",
			siblings: []menuOrder{{1, math.MaxInt32}, {4, math.MaxInt32}, {2, math.MaxInt32}, {3, math.MaxInt32}, {5, math.MaxInt32 - 1}},
			index:    1,
			want:     []menuOrder{{2, math.MaxInt32 - 1}, {3, math.MaxInt32 - 1}},
		},
		{
			name:     "保留无关的空排序值",
			siblings: []menuOrder{{2, 10}, {1, 10}, {3, nullMenuOrder}, {4, nullMenuOrder}},
			index:    1,
			want:     []menuOrder{{1, 9}},
		},
		{
			name:     "移至空排序值之后",
			siblings: []menuOrder{{2, nullMenuOrder}, {3, nullMenuOrder}, {1, 10}},
			index:    2,
			want:     []menuOrder{{1, 0}, {3, 1}, {2, 1}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			changes, ok := planMenuOrderChanges(tt.siblings, tt.index, 0)
			if !ok || !slices.Equal(changes, tt.want) {
				t.Fatalf("排序更新为 %v，期望 %v", changes, tt.want)
			}
		})
	}
}
