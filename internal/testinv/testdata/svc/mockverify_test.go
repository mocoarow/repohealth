package a_test

func calledCheck(t *testing.T) {
	m.AssertCalled(t, "Run")
}

func notCalledCheck(t *testing.T) {
	m.AssertNotCalled(t, "Run")
}

func numberOfCallsCheck(t *testing.T) {
	m.AssertNumberOfCalls(t, "Run", 1)
}

func forObjectsCheck(t *testing.T) {
	mock.AssertExpectationsForObjects(t, m)
}
