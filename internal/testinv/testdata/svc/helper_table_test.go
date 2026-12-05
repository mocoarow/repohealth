package a_test

func contentInvalidCases() []struct {
	name    string
	wantErr string
} {
	return []struct {
		name    string
		wantErr string
	}{
		{name: "a", wantErr: "x"},
		{name: "b", wantErr: "y"},
	}
}
