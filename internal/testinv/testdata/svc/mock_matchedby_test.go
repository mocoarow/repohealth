package a_test

import (
	"testing"

	"github.com/stretchr/testify/mock"
)

func Test_MatchedBy(t *testing.T) {
	m := build(t)
	m.EXPECT().Find(mock.MatchedBy(isOK))
}
