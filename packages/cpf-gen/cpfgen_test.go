package cpfgen_test

import (
	"testing"

	"github.com/LacusSolutions/br-utils-go/packages/cpf-gen"
)

func TestHelloWorld(t *testing.T) {
	t.Parallel()

	if got, want := cpfgen.Name, "cpf-gen"; got != want {
		t.Errorf("Name = %q, want %q", got, want)
	}

	if got, want := cpfgen.Version, "0.0.1"; got != want {
		t.Errorf("Version = %q, want %q", got, want)
	}

	if got, want := cpfgen.HelloWorld(), "Hello from cpf-gen"; got != want {
		t.Errorf("HelloWorld() = %q, want %q", got, want)
	}
}
