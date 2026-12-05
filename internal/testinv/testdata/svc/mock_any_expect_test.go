package a_test

import (
	"testing"

	"github.com/stretchr/testify/mock"
)

func Test_AnyExpect(t *testing.T) {
	m := build(t)
	m.EXPECT().Find(mock.Anything, mock.AnythingOfType("string"), 1)
}
