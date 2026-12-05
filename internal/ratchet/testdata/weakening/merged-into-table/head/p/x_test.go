package p

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNumbers(t *testing.T) {
	tests := []struct {
		got  func() int
		want int
	}{
		{got: one, want: 1},
		{got: two, want: 2},
	}

	for _, tt := range tests {
		assert.Equal(t, tt.want, tt.got())
	}
}
