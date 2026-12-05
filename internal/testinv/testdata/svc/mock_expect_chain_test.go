package a_test

import "testing"

func Test_ExpectChain(t *testing.T) {
	m := build(t)
	m.EXPECT().Find(ctx, "a").Return(1)
}
