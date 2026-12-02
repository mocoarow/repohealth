package a_test

import "testing"

func Test_Run(t *testing.T) {
	t.Run("sub", func(st *testing.T) {
		st.Error("a")
	})
}
