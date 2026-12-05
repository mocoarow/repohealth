package a_test

func uncheckedB() {
	expected := 1
	use(map[string]func(){pkg.K: func() { _ = struct{ want int }{} }})
	use(expected)
}
