package cpfutils_test

import (
	"testing"

	"github.com/LacusSolutions/br-utils-go/packages/cpf-utils"
)

func TestHelloWorld(t *testing.T) {
	t.Parallel()

	if got, want := cpfutils.Name, "cpf-utils"; got != want {
		t.Errorf("Name = %q, want %q", got, want)
	}

	if got, want := cpfutils.Version, "0.0.1"; got != want {
		t.Errorf("Version = %q, want %q", got, want)
	}

	if got, want := cpfutils.HelloWorld(), "Hello from cpf-utils"; got != want {
		t.Errorf("HelloWorld() = %q, want %q", got, want)
	}
}
