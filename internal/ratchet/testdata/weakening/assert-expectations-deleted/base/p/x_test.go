package p

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestA(t *testing.T) {
	m := NewMockStore(t)
	m.EXPECT().Get(1).Return(2)
	assert.Equal(t, 2, use(m))
	m.AssertExpectations(t)
}
