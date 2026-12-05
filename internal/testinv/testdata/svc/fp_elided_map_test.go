package a_test

func elidedA() {
	k := "a"
	_ = map[string]map[string]int{pkg.K: {k: 1}}
}
