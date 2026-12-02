package a_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_ExpectedEqual(t *testing.T) {
	assert.Equal(t,   http  .  StatusOK  ,   got)
}
