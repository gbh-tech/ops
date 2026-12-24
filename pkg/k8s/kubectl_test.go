package k8s

import (
	"slices"
	"testing"
	"time"
)

func TestKubectlArgs(t *testing.T) {
	t.Parallel()

	target := Target{Context: "ctx", Namespace: "example-stage"}
	want := []string{"rollout", "restart", "deployment", "--namespace", "example-stage", "--context", "ctx", "api"}
	if got := RestartArgs(target, "api"); !slices.Equal(got, want) {
		t.Errorf("restart = %v, want %v", got, want)
	}
	if got := RestartArgs(target, ""); !slices.Equal(got, want[:len(want)-1]) {
		t.Errorf("restart all = %v, want %v", got, want[:len(want)-1])
	}
	want = []string{"logs", "deployment/api", "--all-containers", "--since", "10m0s", "--namespace", "example-stage"}
	if got := LogsArgs(Target{Namespace: "example-stage"}, "api", 10*time.Minute); !slices.Equal(got, want) {
		t.Errorf("logs = %v, want %v", got, want)
	}
}
