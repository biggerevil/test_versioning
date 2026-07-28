// Package sdk is a small module used to demonstrate Go module versioning.
package sdk

const version = "v1.0.0"

// Version returns the version represented by this source snapshot.
func Version() string {
	return version
}

