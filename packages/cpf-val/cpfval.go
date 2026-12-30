// Package cpfval provides utility functions to validate CPF (Brazilian Individual
// Taxpayer ID).
//
// This package is part of the 0.0.1 pre-release scaffold; its public API is
// still being designed.
package cpfval

import "github.com/LacusSolutions/br-utils-go/internal/version"

// Name identifies this package.
const Name = "cpf-val"

// Version is the pre-release version shared by all BR Utils packages.
const Version = version.Version

// HelloWorld returns a placeholder greeting identifying this package.
func HelloWorld() string {
	return "Hello from " + Name
}
