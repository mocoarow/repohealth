package a_test

import "testing"

func Test_FpMapKeyRenamed(t *testing.T) {
	key := "a"
	t.Log(map[string]int{key: 1})
}
