package a_test

func genericB[U any](w U) {
	_ = box[U]{}
}
