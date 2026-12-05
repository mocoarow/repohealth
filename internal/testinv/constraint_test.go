package testinv_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Go_shouldAddFileNameConstraint_whenNameEndsWithKnownSuffix(t *testing.T) {
	t.Parallel()

	tests := []struct {
		file string
		want string
	}{
		{"svc/suffix_windows_test.go", "windows"},
		{"svc/suffix_amd64_test.go", "amd64"},
		{"svc/suffix_linux_arm64_test.go", "linux && arm64"},
		{"svc/suffix_small_windows_test.go", "windows && small"},
		{"svc/suffix_or_windows_test.go", "windows && (a || b)"},
		{"svc/suffix_windows.v2_test.go", "windows"},
	}

	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			t.Parallel()

			// given
			// when
			got, err := inventory(t, tt.file)

			// then
			require.NoError(t, err)
			require.Len(t, got, 1)
			assert.Equal(t, tt.want, got[0].Build)
		})
	}
}

func Test_Go_shouldLeaveBuildEmpty_whenNameSuffixIsNotGOOSOrGOARCH(t *testing.T) {
	t.Parallel()

	tests := []struct{ file string }{
		{"svc/suffix_foo_test.go"},
		{"svc/a.pb_windows_test.go"},
	}

	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			t.Parallel()

			// given
			// when
			got, err := inventory(t, tt.file)

			// then
			require.NoError(t, err)
			require.Len(t, got, 1)
			assert.Empty(t, got[0].Build)
		})
	}
}

func Test_Go_shouldLeaveBuildEmpty_whenGOOSIsTheWholeName(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/windows_test.go"

	// when
	got, err := inventory(t, file)

	// then
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Empty(t, got[0].Build)
}
