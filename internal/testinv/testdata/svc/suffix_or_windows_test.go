//go:build a || b

package a_test

import "testing"

func Test_Suffix(t *testing.T) {
	t.Error("a")
}
