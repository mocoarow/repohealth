package a_test

import (
	"testing"

	tm "github.com/stretchr/testify/mock"
)

func Test_AnyAlias(t *testing.T) {
	m := build(t)
	m.EXPECT().Find(tm.Anything)
}
