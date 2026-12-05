package a_test

import (
	"testing"

	"github.com/stretchr/testify/mock"
)

func Test_AnyOn(t *testing.T) {
	m := build(t)
	m.On("Find", mock.Anything, 1)
}
