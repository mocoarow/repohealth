package p_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"example.com/p"
)

func Test_Double_shouldReturnTwice_whenInputIsPositive(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		in, want int
	}{
		{name: "one", in: 1, want: 2},
		{name: "two", in: 2, want: 4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, p.Double(tt.in))
		})
	}
}
