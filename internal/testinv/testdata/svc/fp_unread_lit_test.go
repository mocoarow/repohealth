package a_test

func unreadLitA(ref int) {
	use(map[string]func(){pkg.K: func() { use(ref) }})
}
