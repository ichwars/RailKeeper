package releaseversion

import "testing"

func TestCompare(t *testing.T) {
	for _, test := range []struct{ newer, older string }{
		{"v0.3.1-beta.10", "0.3.1-beta.9"},
		{"0.3.1", "0.3.1-beta.10"},
		{"0.1.20.4", "0.1.20.3"},
		{"0.1.21", "0.1.20.4"},
		{"0.3.1-beta.1", "0.2.9"},
	} {
		if Compare(test.newer, test.older) <= 0 || Compare(test.older, test.newer) >= 0 {
			t.Errorf("%s must be newer than %s", test.newer, test.older)
		}
	}
	if Compare("v0.3.1+build", "0.3.1") != 0 {
		t.Error("build metadata must not change precedence")
	}
}
