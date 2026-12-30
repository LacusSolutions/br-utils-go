package brutilscommons_test

import (
	"testing"

	"github.com/LacusSolutions/br-utils-go/packages/br-utils-commons"
)

func TestHelloWorld(t *testing.T) {
	t.Parallel()

	if got, want := brutilscommons.Name, "br-utils-commons"; got != want {
		t.Errorf("Name = %q, want %q", got, want)
	}

	if got, want := brutilscommons.Version, "0.0.1"; got != want {
		t.Errorf("Version = %q, want %q", got, want)
	}

	if got, want := brutilscommons.HelloWorld(), "Hello from br-utils-commons"; got != want {
		t.Errorf("HelloWorld() = %q, want %q", got, want)
	}
}
