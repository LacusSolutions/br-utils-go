package cnpjfmt_test

import (
	"testing"

	"github.com/LacusSolutions/br-utils-go/packages/cnpj-fmt"
)

func TestHelloWorld(t *testing.T) {
	t.Parallel()

	if got, want := cnpjfmt.Name, "cnpj-fmt"; got != want {
		t.Errorf("Name = %q, want %q", got, want)
	}

	if got, want := cnpjfmt.Version, "0.0.1"; got != want {
		t.Errorf("Version = %q, want %q", got, want)
	}

	if got, want := cnpjfmt.HelloWorld(), "Hello from cnpj-fmt"; got != want {
		t.Errorf("HelloWorld() = %q, want %q", got, want)
	}
}
