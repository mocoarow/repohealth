package p

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestA(t *testing.T) {
	m := NewMockStore(t)
	m.EXPECT().Get(mock.Anything).Return(2)
	assert.Equal(t, 2, use(m))
}
