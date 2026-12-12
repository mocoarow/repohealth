package seed_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"example.com/seed"
)

func entriesBySeedKey(entries []seed.CSVWorkbookEntry) map[string]seed.CSVWorkbookEntry {
	out := map[string]seed.CSVWorkbookEntry{}
	for _, e := range entries {
		out[e.SeedKey] = e
	}

	return out
}

func Test_DefaultCSVManifest_shouldMapCEFRB1OrderingWorkbookToGeneratedCSV(t *testing.T) {
	t.Parallel()

	manifest := seed.DefaultCSVManifest()

	assert.Equal(t, seed.CSVWorkbookEntry{
		SeedKey:   "cefr-b1-ordering-v1",
		GCSObject: "cefr_b1_ordering.csv",
	}, entriesBySeedKey(manifest.Workbooks)["cefr-b1-ordering-v1"])
}

func Test_DefaultCSVManifest_shouldMapWordFillWorkbookToGeneratedCSV(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		want seed.CSVWorkbookEntry
	}{
		{
			name: "a1",
			want: seed.CSVWorkbookEntry{SeedKey: "cefr-a1-wordfill-v1", GCSObject: "cefr_a1_questions.csv"},
		},
		{
			name: "a2",
			want: seed.CSVWorkbookEntry{SeedKey: "cefr-a2-wordfill-v1", GCSObject: "cefr_a2_questions.csv"},
		},
		{
			name: "b2",
			want: seed.CSVWorkbookEntry{SeedKey: "cefr-b2-wordfill-v1", GCSObject: "cefr_b2_questions.csv"},
		},
		{
			name: "c1",
			want: seed.CSVWorkbookEntry{SeedKey: "cefr-c1-wordfill-v1", GCSObject: "cefr_c1_questions.csv"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			manifest := seed.DefaultCSVManifest()

			assert.Equal(t, tt.want, entriesBySeedKey(manifest.Workbooks)[tt.want.SeedKey])
		})
	}
}
