//go:build !functional && !integration

package ocpp21types

import "testing"

// A write through the pointer or its copy does not change the other.
func TestCopyPointer(t *testing.T) {
	t.Parallel()

	const (
		before = "before"
		after  = "after"
	)

	if copyPointer[string](nil) != nil {
		t.Error("the copy of nil is not nil")
	}

	value := before
	copied := copyPointer(&value)
	value = after

	if *copied != before {
		t.Errorf("the copy is %q, want %q", *copied, before)
	}

	value = before
	*copied = after

	if value != before {
		t.Errorf("the value is %q, want %q", value, before)
	}
}
