package cpfdv_test

import (
	"testing"

	"github.com/LacusSolutions/br-utils-go/packages/cpf-dv"
)

func TestHelloWorld(t *testing.T) {
	t.Parallel()

	if got, want := cpfdv.Name, "cpf-dv"; got != want {
		t.Errorf("Name = %q, want %q", got, want)
	}

	if got, want := cpfdv.Version, "0.0.1"; got != want {
		t.Errorf("Version = %q, want %q", got, want)
	}

	if got, want := cpfdv.HelloWorld(), "Hello from cpf-dv"; got != want {
		t.Errorf("HelloWorld() = %q, want %q", got, want)
	}
}
