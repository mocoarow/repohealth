package a_test

type tc struct{ call callFn }

func fieldCallA(tt tc, ctx int, cmd int) {
	tt.call(ctx, cmd)
}
