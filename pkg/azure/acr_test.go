package azure

import (
	"slices"
	"testing"
)

func TestAcrLoginArgs(t *testing.T) {
	t.Parallel()

	want := []string{"acr", "login", "--name", "example.azurecr.io", "--subscription", "sub"}
	for _, url := range []string{"example.azurecr.io", "https://example.azurecr.io/stage"} {
		if got, err := acrLoginArgs(url, "sub"); err != nil || !slices.Equal(got, want) {
			t.Errorf("acrLoginArgs(%q) = %v, %v, want %v", url, got, err, want)
		}
	}
	for _, url := range []string{"", ".azurecr.io", "example.com", "example.azurecr.io.example.com"} {
		if got, err := acrLoginArgs(url, "sub"); err == nil {
			t.Errorf("acrLoginArgs(%q) = %v, want an error", url, got)
		}
	}
}
