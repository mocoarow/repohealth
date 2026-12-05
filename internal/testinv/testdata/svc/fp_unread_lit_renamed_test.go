package a_test

func unreadLitB(val int) {
	use(map[string]func(){pkg.K: func() { use(val) }})
}
