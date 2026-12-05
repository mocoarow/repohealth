package a_test

import (
	"testing"

	other "example.com/other"
)

func Test_AnyOther(t *testing.T) {
	m := build(t)
	m.EXPECT().Find(other.Anything)
}
