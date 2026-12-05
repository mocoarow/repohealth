package a_test

import "testing"

var pkgTests = []struct{ name string }{
	{name: "a"},
	{name: "b"},
}

func Test_PkgTable(t *testing.T) {
	for _, tt := range pkgTests {
		t.Log(tt.name)
	}
}
