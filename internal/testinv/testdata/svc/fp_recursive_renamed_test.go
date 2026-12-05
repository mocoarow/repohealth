package a_test

func drain(m int) int {
	if m == 0 {
		return 0
	}
	return drain(m - 1)
}
