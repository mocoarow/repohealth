package p

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDouble(t *testing.T) {
	tests := []struct{ in, want int }{
		{in: 1, want: 2},
		{in: 2, want: 4},
	}

	for _, tt := range tests {
		assert.Equal(t, tt.want, double(tt.in))
	}
}
