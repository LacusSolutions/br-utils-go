package brutils_test

import (
	"testing"

	"github.com/LacusSolutions/br-utils-go/packages/br-utils"
)

func TestHelloWorld(t *testing.T) {
	t.Parallel()

	if got, want := brutils.Name, "br-utils"; got != want {
		t.Errorf("Name = %q, want %q", got, want)
	}

	if got, want := brutils.Version, "0.0.1"; got != want {
		t.Errorf("Version = %q, want %q", got, want)
	}

	if got, want := brutils.HelloWorld(), "Hello from br-utils"; got != want {
		t.Errorf("HelloWorld() = %q, want %q", got, want)
	}
}
