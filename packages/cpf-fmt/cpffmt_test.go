package cpffmt_test

import (
	"testing"

	"github.com/LacusSolutions/br-utils-go/packages/cpf-fmt"
)

func TestHelloWorld(t *testing.T) {
	t.Parallel()

	if got, want := cpffmt.Name, "cpf-fmt"; got != want {
		t.Errorf("Name = %q, want %q", got, want)
	}

	if got, want := cpffmt.Version, "0.0.1"; got != want {
		t.Errorf("Version = %q, want %q", got, want)
	}

	if got, want := cpffmt.HelloWorld(), "Hello from cpf-fmt"; got != want {
		t.Errorf("HelloWorld() = %q, want %q", got, want)
	}
}
