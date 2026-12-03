// Package test provides helpers for testing
package test

import (
	"testing"

	color "github.com/SergeyDarn/go-utils/color"
)

func TestPanic(t *testing.T, testName string, functionToTest func()) {
	t.Helper()

	defer func() { _ = recover() }()

	functionToTest()

	t.Errorf(color.Error("Expected test %s to error."), testName)
}

func HandleError(t *testing.T, err error) {
	if err != nil {
		t.Fatal(color.Error(err.Error()))
	}
}
