package p

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestA(t *testing.T) {
	if one() != 1 {
		t.Errorf("got %d", one())
	}
}
