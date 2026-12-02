package a_test

import "testing"

func Test_RunVariable(t *testing.T) {
	name := "x"
	t.Run(name, func(t *testing.T) {})
}
