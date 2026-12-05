package p

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestA(t *testing.T) {
	tests := []struct{ in, want int }{
		{in: 1, want: 3},
	}

	for _, tt := range tests {
		assert.Equal(t, tt.want, double(tt.in))
	}
}
