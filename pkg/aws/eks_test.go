package aws

import (
	"slices"
	"testing"
)

func TestEksArgs(t *testing.T) {
	t.Parallel()

	want := []string{"eks", "update-kubeconfig", "--region", "us-east-1", "--name", "example"}
	if got := eksArgs("us-east-1", "example", ""); !slices.Equal(got, want) {
		t.Errorf("args = %v, want %v", got, want)
	}
	want = append(want, "--alias", "ctx")
	if got := eksArgs("us-east-1", "example", "ctx"); !slices.Equal(got, want) {
		t.Errorf("args = %v, want %v", got, want)
	}
}
