package ratchet_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/mocoarow/repohealth/internal/gitlog"
	"github.com/mocoarow/repohealth/internal/ratchet"
)

const (
	doubleFile    = "p/x_test.go"
	counterFile   = "p/counter_test.go"
	renamedDouble = "p/p_test.Test_Double_shouldReturnTwice"
)

func removedTest(target, file string) ratchet.Finding {
	return ratchet.Finding{Metric: ratchet.MetricTestRemoved, Target: target, Base: 1, Head: 0, File: file}
}

func renamedFinding(metric ratchet.Metric, base, head float64, detail string) ratchet.Finding {
	return ratchet.Finding{Metric: metric, Target: renamedDouble, Base: base, Head: head, Detail: detail, File: doubleFile}
}

func Test_Compare_shouldNotReport_whenTestedMethodsAreDeletedWithTheirTests(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "target-method-gone", modified("token/access_token.go"))

	// when
	got := ratchet.Compare(in)

	// then
	assert.Empty(t, got.Findings)
}

func Test_Compare_shouldNotReport_whenTestedFuncIsRenamedAndItsTestDeleted(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "target-func-renamed", modified("p/x.go"))

	// when
	got := ratchet.Compare(in)

	// then
	assert.Empty(t, got.Findings)
}

func Test_Compare_shouldReportTestRemoved_whenMeasurementLacksDecls(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		caseName     string
		baseHasDecls bool
		headHasDecls bool
		want         ratchet.Finding
	}{
		{
			name:         "head without decls, target gone",
			caseName:     "target-func-renamed",
			baseHasDecls: true,
			headHasDecls: false,
			want:         removedTest("p/p_test.Test_Foo_shouldReturnOne", doubleFile),
		},
		{
			name:         "base without decls, target gone",
			caseName:     "target-func-renamed",
			baseHasDecls: false,
			headHasDecls: true,
			want:         removedTest("p/p_test.Test_Foo_shouldReturnOne", doubleFile),
		},
		{
			name:         "head without decls, condition dropped",
			caseName:     "target-into-table",
			baseHasDecls: true,
			headHasDecls: false,
			want:         removedTest("p/p_test.Test_Double_shouldReturnTwice_whenInputIsOne", doubleFile),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			in := weakeningInput(t, tt.caseName, modified("p/x.go"))
			in.Base.HasDecls = tt.baseHasDecls
			in.Head.HasDecls = tt.headHasDecls

			// when
			got := ratchet.Compare(in)

			// then
			assert.Equal(t, []ratchet.Finding{tt.want}, got.Findings)
		})
	}
}

func Test_Compare_shouldNotReport_whenTestIsRenamedToDropItsCondition(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		caseName string
		changes  []gitlog.Change
	}{
		{name: "rows added", caseName: "target-condition-dropped", changes: []gitlog.Change{modified("seed/manifest/csv_workbooks.yaml")}},
		{name: "single case becomes table", caseName: "target-into-table", changes: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			in := weakeningInput(t, tt.caseName, tt.changes...)

			// when
			got := ratchet.Compare(in)

			// then
			assert.Empty(t, got.Findings)
		})
	}
}

func Test_Compare_shouldReportTestRemoved_whenTargetCannotExplainTheRemoval(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		caseName string
		want     []ratchet.Finding
	}{
		{
			name:     "condition replaced",
			caseName: "target-condition-replaced",
			want:     []ratchet.Finding{removedTest("p/p_test.Test_Double_shouldReturnTwice_whenInputIsOne", doubleFile)},
		},
		{
			name:     "condition added",
			caseName: "target-condition-added",
			want:     []ratchet.Finding{removedTest(renamedDouble, doubleFile)},
		},
		{
			name:     "name extended",
			caseName: "target-name-extended",
			want:     []ratchet.Finding{removedTest(renamedDouble, doubleFile)},
		},
		{
			name:     "two head tests for the target",
			caseName: "target-split",
			want:     []ratchet.Finding{removedTest("p/p_test.Test_Double_shouldReturnTwice_whenInputIsOne", doubleFile)},
		},
		{
			name:     "two base tests merged into one",
			caseName: "target-merged",
			want: []ratchet.Finding{
				removedTest("p/p_test.Test_Double_shouldReturnTwice_whenOne", doubleFile),
				removedTest("p/p_test.Test_Double_shouldReturnTwice_whenTwo", doubleFile),
			},
		},
		{
			name:     "receiver changed to value",
			caseName: "target-receiver-value",
			want:     []ratchet.Finding{removedTest("p/p_test.Test_Counter_Inc_shouldAddOne", counterFile)},
		},
		{
			name:     "receiver changed to pointer",
			caseName: "target-receiver-pointer",
			want:     []ratchet.Finding{removedTest("p/p_test.Test_Counter_Inc_shouldAddOne", counterFile)},
		},
		{
			name:     "another method tested",
			caseName: "target-other-method",
			want:     []ratchet.Finding{removedTest("p/p_test.Test_Counter_Inc_shouldAddOne", counterFile)},
		},
		{
			name:     "target moved to another package",
			caseName: "target-moved-package",
			want:     []ratchet.Finding{removedTest(renamedDouble, doubleFile)},
		},
		{
			name:     "target moved into generated code",
			caseName: "target-moved-into-generated",
			want:     []ratchet.Finding{removedTest(renamedDouble, doubleFile)},
		},
		{
			name:     "target not declared in base",
			caseName: "target-unknown",
			want:     []ratchet.Finding{removedTest("p/p_test.Test_Triple_shouldReturnThrice", doubleFile)},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			in := weakeningInput(t, tt.caseName, modified("p/x.go"))

			// when
			got := ratchet.Compare(in)

			// then
			assert.Equal(t, tt.want, got.Findings)
		})
	}
}

func Test_Compare_shouldJudgeRenamedPair_whenTestIsRenamedToDropItsCondition(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		caseName string
		changes  []gitlog.Change
		want     ratchet.Finding
	}{
		{
			name:     "rows removed",
			caseName: "rename-rows-removed",
			want:     renamedFinding(ratchet.MetricCaseRemoved, 2, 1, "table rows"),
		},
		{
			name:     "check removed",
			caseName: "rename-check-removed",
			want:     renamedFinding(ratchet.MetricCheckRemoved, 2, 1, "Equal"),
		},
		{
			name:     "check weakened",
			caseName: "rename-check-weakened",
			want:     renamedFinding(ratchet.MetricCheckWeakened, 1, 0, "Equal -> NotZero"),
		},
		{
			name:     "skip added",
			caseName: "rename-skip-added",
			want:     renamedFinding(ratchet.MetricTestDisabled, 0, 1, "t.Skip"),
		},
		{
			name:     "expected value changed with production",
			caseName: "rename-want-changes",
			changes:  []gitlog.Change{modified("p/x.go")},
			want:     renamedFinding(ratchet.MetricExpectedChanged, 1, 0, "2"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			in := weakeningInput(t, tt.caseName, tt.changes...)

			// when
			got := ratchet.Compare(in)

			// then
			assert.Equal(t, []ratchet.Finding{tt.want}, got.Findings)
		})
	}
}
