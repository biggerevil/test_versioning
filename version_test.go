package sdk

import "testing"

func TestVersion(t *testing.T) {
	if got, want := Version(), "v2.1.0"; got != want {
		t.Fatalf("Version() = %q, want %q", got, want)
	}
}
