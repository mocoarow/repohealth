package a_test

type tc struct{ call callFn }

func fieldCallB(row tc, c int, d int) {
	row.call(c, d)
}
