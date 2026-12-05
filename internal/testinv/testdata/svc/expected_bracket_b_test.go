package a_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_BracketB(t *testing.T) {
	assert.Equal(t, F[
		int,
		string,
	](1), got)
}
