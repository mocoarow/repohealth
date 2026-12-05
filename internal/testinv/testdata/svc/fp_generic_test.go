package a_test

func genericA[T any](v T) {
	_ = box[T]{}
}
