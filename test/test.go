// Package test provides helpers for testing
package test

import (
	"errors"
	"slices"
	"testing"
)

func TestPanic(t *testing.T, testName string, functionToTest func()) {
	t.Helper()

	defer func() { _ = recover() }()

	functionToTest()

	t.Errorf("Expected test %s to panic.", testName)
}

func AssertEqual(t *testing.T, got, want any, desc string) {
	t.Helper()

	switch want.(type) {
	case string:
		if got != want {
			t.Errorf("%s: got %q want %q", desc, got, want)
		}
	case int:
		if got != want {
			t.Errorf("%s: got %d want %d", desc, got, want)
		}
	default:
		panic("cannot AssertEqual for type other than string or int")
	}
}

func AssertEqualSlices[T comparable](t *testing.T, got, want []T, desc string) {
	t.Helper()

	if !slices.Equal(got, want) {
		t.Errorf("%s: got %v (len %d) want %v (len %d)", desc, got, len(got), want, len(want))
	}
}

func AssertError(t *testing.T, got, want error) {
	t.Helper()

	if got == nil {
		t.Fatalf("didn't get an error. want %q", want)
	}

	if !errors.Is(got, want) {
		t.Errorf("got an error %q want %q", got, want)
	}
}

func AssertNoError(t *testing.T, got error) {
	t.Helper()

	if got != nil {
		t.Errorf("got an error %q but didn't want one", got)
	}
}
