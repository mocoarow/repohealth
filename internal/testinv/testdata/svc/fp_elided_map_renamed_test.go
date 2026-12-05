package a_test

func elidedB() {
	key := "a"
	_ = map[string]map[string]int{pkg.K: {key: 1}}
}
