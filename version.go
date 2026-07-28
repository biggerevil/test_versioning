// Package sdk is a small module used to demonstrate Go module versioning.
package sdk

const version = "v1.1.1"

// Version returns the version represented by this source snapshot.
func Version() string {
	return version
}
