package a_test

func guardA(x any) {
	switch v := x.(type) {
	case int:
		use(v)
	}
}
