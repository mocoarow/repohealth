package ratchet_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/mocoarow/repohealth/internal/ratchet"
)

func Test_Approval_Valid_shouldReturnFalse_whenFirstAttempt(t *testing.T) {
	t.Parallel()

	// given
	a := ratchet.Approval{Actor: "alice", Attempt: 1, Labels: []string{ratchet.AllowLabel}}

	// when
	got := a.Valid([]string{"alice"})

	// then
	assert.False(t, got)
}

func Test_Approval_Valid_shouldReturnFalse_whenLabelIsMissing(t *testing.T) {
	t.Parallel()

	// given
	a := ratchet.Approval{Actor: "alice", Attempt: 2, Labels: []string{"other"}}

	// when
	got := a.Valid([]string{"alice"})

	// then
	assert.False(t, got)
}

func Test_Approval_Valid_shouldReturnFalse_whenActorIsNotApprover(t *testing.T) {
	t.Parallel()

	// given
	a := ratchet.Approval{Actor: "mallory", Attempt: 2, Labels: []string{ratchet.AllowLabel}}

	// when
	got := a.Valid([]string{"alice"})

	// then
	assert.False(t, got)
}

func Test_Approval_Valid_shouldReturnFalse_whenApproversAreEmpty(t *testing.T) {
	t.Parallel()

	// given
	a := ratchet.Approval{Actor: "", Attempt: 2, Labels: []string{ratchet.AllowLabel}}

	// when
	got := a.Valid(nil)

	// then
	assert.False(t, got)
}

func Test_Approval_Valid_shouldReturnTrue_whenApproverRerunsWithLabel(t *testing.T) {
	t.Parallel()

	// given
	a := ratchet.Approval{Actor: "alice", Attempt: 2, Labels: []string{"other", ratchet.AllowLabel}}

	// when
	got := a.Valid([]string{"bob", "alice"})

	// then
	assert.True(t, got)
}
