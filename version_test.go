package sdk

import "testing"

func TestVersion(t *testing.T) {
	if got, want := Version(), "v1.1.1"; got != want {
		t.Fatalf("Version() = %q, want %q", got, want)
	}
}
