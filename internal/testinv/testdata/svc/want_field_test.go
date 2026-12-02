package a_test

import "testing"

func Test_WantField(t *testing.T) {
	tests := []struct {
		name       string
		wantStatus int
		ExpectBody string
	}{
		{name: "ok", wantStatus: 200, ExpectBody: "x"},
	}
	for _, tt := range tests {
		t.Log(tt.name)
	}
}
