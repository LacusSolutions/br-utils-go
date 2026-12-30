package cnpjdv_test

import (
	"testing"

	"github.com/LacusSolutions/br-utils-go/packages/cnpj-dv"
)

func TestHelloWorld(t *testing.T) {
	t.Parallel()

	if got, want := cnpjdv.Name, "cnpj-dv"; got != want {
		t.Errorf("Name = %q, want %q", got, want)
	}

	if got, want := cnpjdv.Version, "0.0.1"; got != want {
		t.Errorf("Version = %q, want %q", got, want)
	}

	if got, want := cnpjdv.HelloWorld(), "Hello from cnpj-dv"; got != want {
		t.Errorf("HelloWorld() = %q, want %q", got, want)
	}
}
