package a_test

func guardB(x any) {
	switch w := x.(type) {
	case int:
		use(w)
	}
}
