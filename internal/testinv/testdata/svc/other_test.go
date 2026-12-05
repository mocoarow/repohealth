package a_test

import (
	"errors"
	"strings"
	"testing"
)

func Test_Other(t *testing.T) {
	err := errors.New("x")
	_ = err.Error()

	var b strings.Builder
	b.Errorf("y")
}
