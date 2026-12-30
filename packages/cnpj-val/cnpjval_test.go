package cnpjval_test

import (
	"testing"

	"github.com/LacusSolutions/br-utils-go/packages/cnpj-val"
)

func TestHelloWorld(t *testing.T) {
	t.Parallel()

	if got, want := cnpjval.Name, "cnpj-val"; got != want {
		t.Errorf("Name = %q, want %q", got, want)
	}

	if got, want := cnpjval.Version, "0.0.1"; got != want {
		t.Errorf("Version = %q, want %q", got, want)
	}

	if got, want := cnpjval.HelloWorld(), "Hello from cnpj-val"; got != want {
		t.Errorf("HelloWorld() = %q, want %q", got, want)
	}
}
