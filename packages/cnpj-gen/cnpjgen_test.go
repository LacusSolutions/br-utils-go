package cnpjgen_test

import (
	"testing"

	"github.com/LacusSolutions/br-utils-go/packages/cnpj-gen"
)

func TestHelloWorld(t *testing.T) {
	t.Parallel()

	if got, want := cnpjgen.Name, "cnpj-gen"; got != want {
		t.Errorf("Name = %q, want %q", got, want)
	}

	if got, want := cnpjgen.Version, "0.0.1"; got != want {
		t.Errorf("Version = %q, want %q", got, want)
	}

	if got, want := cnpjgen.HelloWorld(), "Hello from cnpj-gen"; got != want {
		t.Errorf("HelloWorld() = %q, want %q", got, want)
	}
}
