package merge

import (
	"reflect"
	"testing"
)

func TestMerge(t *testing.T) {
	tests := []struct {
		name        string
		collection1 []int // descending
		collection2 []int // ascending
		collection3 []int // ascending
		want        []int
	}{
		{
			name:        "basic case",
			collection1: []int{9, 6, 3, 1},
			collection2: []int{2, 4, 5},
			collection3: []int{0, 7, 8, 10},
			want:        []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
		},
		{
			name:        "all empty",
			collection1: []int{},
			collection2: []int{},
			collection3: []int{},
			want:        []int{},
		},
		{
			name:        "first collection empty",
			collection1: []int{},
			collection2: []int{1, 3},
			collection3: []int{2, 4},
			want:        []int{1, 2, 3, 4},
		},
		{
			name:        "second collection empty",
			collection1: []int{5, 3, 1},
			collection2: []int{},
			collection3: []int{2, 4, 6},
			want:        []int{1, 2, 3, 4, 5, 6},
		},
		{
			name:        "third collection empty",
			collection1: []int{10, 5},
			collection2: []int{1, 7},
			collection3: []int{},
			want:        []int{1, 5, 7, 10},
		},
		{
			name:        "single element each",
			collection1: []int{3},
			collection2: []int{1},
			collection3: []int{2},
			want:        []int{1, 2, 3},
		},
		{
			name:        "with duplicates",
			collection1: []int{5, 3, 3, 1},
			collection2: []int{1, 3, 5},
			collection3: []int{2, 3, 4},
			want:        []int{1, 1, 2, 3, 3, 3, 3, 4, 5, 5},
		},
		{
			name:        "with negative numbers",
			collection1: []int{4, 0, -3, -5},
			collection2: []int{-2, 1, 6},
			collection3: []int{-10, -1, 3},
			want:        []int{-10, -5, -3, -2, -1, 0, 1, 3, 4, 6},
		},
		{
			name:        "nil slices treated as empty",
			collection1: nil,
			collection2: nil,
			collection3: nil,
			want:        []int{},
		},
		{
			name:        "large overlapping ranges",
			collection1: []int{20, 15, 10, 5, 0},
			collection2: []int{1, 2, 3, 4, 6, 7, 8, 9},
			collection3: []int{11, 12, 13, 14, 16, 17, 18, 19},
			want:        []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Merge(tc.collection1, tc.collection2, tc.collection3)
			// treat nil result same as empty slice for comparison
			if len(got) == 0 && len(tc.want) == 0 {
				return
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Merge(%v, %v, %v)\n  got  %v\n  want %v",
					tc.collection1, tc.collection2, tc.collection3, got, tc.want)
			}
		})
	}
}
