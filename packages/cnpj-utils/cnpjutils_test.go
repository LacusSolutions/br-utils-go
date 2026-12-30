package cnpjutils_test

import (
	"testing"

	"github.com/LacusSolutions/br-utils-go/packages/cnpj-utils"
)

func TestHelloWorld(t *testing.T) {
	t.Parallel()

	if got, want := cnpjutils.Name, "cnpj-utils"; got != want {
		t.Errorf("Name = %q, want %q", got, want)
	}

	if got, want := cnpjutils.Version, "0.0.1"; got != want {
		t.Errorf("Version = %q, want %q", got, want)
	}

	if got, want := cnpjutils.HelloWorld(), "Hello from cnpj-utils"; got != want {
		t.Errorf("HelloWorld() = %q, want %q", got, want)
	}
}
