package split

import (
	"testing"
)

func TestSplit(t *testing.T) {
	tests := []struct {
		input string
		sep   rune
		want  []string
	}{
		{"a:b:c", ':', []string{"a", "b", "c"}},
		{"", ':', []string{}},
		{"pipi/popo/wawa", '/', []string{"pipi", "popo", "wawa"}},
	}
	for _, test := range tests {
		got := Split(test.input, test.sep)
		if len(test.want) != len(got) {
			t.Errorf("Split(%v, %v) = %v != %v, len not eq", test.input, test.sep, got, test.want)
			continue
		}
		for idx, gotArg := range got {
			if test.want[idx] != gotArg {
				t.Errorf("Split(%v, %v)[%v] != %v", test.input, test.sep, idx, test.want)
				break
			}
		}
	}
}
