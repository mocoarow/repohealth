package p

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestA(t *testing.T) {
	m := &MockStore{}
	m.EXPECT().Get(1).Return(2)
	assert.Equal(t, 2, use(m))
}
