package cpfval_test

import (
	"testing"

	"go.lacus.solutions/cpf-val"
)

func TestHelloWorld(t *testing.T) {
	t.Parallel()

	if got, want := cpfval.Name, "cpf-val"; got != want {
		t.Errorf("Name = %q, want %q", got, want)
	}

	if got, want := cpfval.Version, "0.0.1"; got != want {
		t.Errorf("Version = %q, want %q", got, want)
	}

	if got, want := cpfval.HelloWorld(), "Hello from cpf-val"; got != want {
		t.Errorf("HelloWorld() = %q, want %q", got, want)
	}
}
