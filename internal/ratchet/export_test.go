package ratchet

// IsTracked exposes isTracked to the tests.
func IsTracked(p string) bool { return isTracked(p) }

// MaxExpectedDetail exposes maxExpectedDetail to the tests.
const MaxExpectedDetail = maxExpectedDetail

// MaxShownAnnotations exposes maxShownAnnotations to the tests.
const MaxShownAnnotations = maxShownAnnotations
