package k8s

import (
	"slices"
	"testing"
)

func TestAksCredentialsCommand(t *testing.T) {
	t.Parallel()

	cluster := AKSCluster{Name: "example", ResourceGroup: "example-rg", Subscription: "sub"}
	want := []string{
		"az", "aks", "get-credentials", "--resource-group", "example-rg", "--name", "example",
		"--subscription", "sub", "--overwrite-existing",
	}
	if got := aksCredentialsCommand(cluster); !slices.Equal(got, want) {
		t.Errorf("command = %v, want %v", got, want)
	}
	cluster.Context = "ctx"
	if got := aksCredentialsCommand(cluster); !slices.Equal(got, append(want, "--context", "ctx")) {
		t.Errorf("command = %v, want the context", got)
	}
}
