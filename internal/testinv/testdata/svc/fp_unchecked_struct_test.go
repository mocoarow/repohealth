package a_test

func uncheckedA() {
	want := 1
	use(map[string]func(){pkg.K: func() { _ = struct{ want int }{} }})
	use(want)
}
