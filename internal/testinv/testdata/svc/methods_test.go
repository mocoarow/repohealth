package a_test

type aMocks struct{}

type bMocks struct{}

func (m aMocks) newCommand() {}

func (m *bMocks) newCommand() {}
