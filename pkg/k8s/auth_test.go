package k8s

import (
	"slices"
	"testing"
)

func TestAksCredentialsCommand(t *testing.T) {
	t.Parallel()

	base := []string{"az", "aks", "get-credentials", "--resource-group", "example-rg", "--name", "example"}

	if got := aksCredentialsCommand("example", "example-rg", false); !slices.Equal(got, base) {
		t.Errorf("command = %v, want %v", got, base)
	}
	want := append(slices.Clone(base), "--overwrite-existing")
	if got := aksCredentialsCommand("example", "example-rg", true); !slices.Equal(got, want) {
		t.Errorf("command = %v, want %v", got, want)
	}
}
