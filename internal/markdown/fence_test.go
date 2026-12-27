package markdown

import (
	"slices"
	"testing"
)

func TestFenceContains(t *testing.T) {
	tests := []struct {
		name  string
		lines []string
		want  []bool
	}{
		{"block", []string{"a", "```yaml", "b", "```", "c"}, []bool{false, true, true, true, false}},
		{"shorter marker inside", []string{"````", "```", "````", "c"}, []bool{true, true, true, false}},
		{"other marker inside", []string{"~~~", "```", "~~~", "c"}, []bool{true, true, true, false}},
		{"closing line with text", []string{"```", "``` b", "```", "c"}, []bool{true, true, true, false}},
		{"indented", []string{"  ```", "b", "  ```", "c"}, []bool{true, true, true, false}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var fence Fence
			var got []bool
			for _, line := range test.lines {
				got = append(got, fence.Contains(line))
			}
			if !slices.Equal(got, test.want) {
				t.Errorf("got %v, want %v", got, test.want)
			}
		})
	}
}
