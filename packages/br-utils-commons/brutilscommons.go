// Package brutilscommons provides reusable utilities shared by the BR Utils
// packages.
//
// This package is part of the 0.0.1 pre-release scaffold; its public API is
// still being designed.
package brutilscommons

import "github.com/LacusSolutions/br-utils-go/internal/version"

// Name identifies this package.
const Name = "br-utils-commons"

// Version is the pre-release version shared by all BR Utils packages.
const Version = version.Version

// HelloWorld returns a placeholder greeting identifying this package.
func HelloWorld() string {
	return "Hello from " + Name
}
