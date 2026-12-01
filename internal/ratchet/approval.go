package ratchet

import "slices"

// AllowLabel is the pull request label that lets an approver accept findings.
const AllowLabel = "ratchet-allow"

// minApprovedAttempt is the first workflow run attempt that can carry an approval.
// A new push always starts at attempt 1, so only a re-run after the push can be approved.
const minApprovedAttempt = 2

// Approval is who re-ran the check, and with which labels on the pull request.
type Approval struct {
	Actor   string
	Attempt int
	Labels  []string
}

// Valid reports whether an approver re-ran the check while the pull request carried AllowLabel.
func (a Approval) Valid(approvers []string) bool {
	return a.Attempt >= minApprovedAttempt &&
		slices.Contains(approvers, a.Actor) &&
		slices.Contains(a.Labels, AllowLabel)
}
