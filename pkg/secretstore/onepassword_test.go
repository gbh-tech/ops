package secretstore

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
)

// itemJSON has the shape of the "op item get --format json" output in the
// 1Password CLI docs: a built-in field, a field in a section, and an empty
// field, which has no "value" key.
const itemJSON = `{
  "id": "aaaaaaaaaaaaaaaaaaaaaaaaaa",
  "title": "example-app/local",
  "version": 3,
  "vault": { "id": "bbbbbbbbbbbbbbbbbbbbbbbbbb" },
  "category": "SECURE_NOTE",
  "sections": [ { "id": "cccccccccccccccccccccccccc", "label": "credentials" } ],
  "fields": [
    {
      "id": "notesPlain", "type": "STRING", "purpose": "NOTES", "label": "notesPlain",
      "reference": "op://example/example-app/local/notesPlain"
    },
    {
      "id": "dddddddddddddddddddddddddd", "type": "CONCEALED", "label": "DATABASE_URL",
      "value": "postgres://user:p'a$$@localhost/db",
      "reference": "op://example/example-app/local/DATABASE_URL"
    },
    {
      "id": "eeeeeeeeeeeeeeeeeeeeeeeeee",
      "section": { "id": "cccccccccccccccccccccccccc", "label": "credentials" },
      "type": "CONCEALED", "label": "API_TOKEN", "value": "token-1"
    },
    { "id": "ffffffffffffffffffffffffff", "type": "STRING", "label": "DUPLICATE", "value": "one" },
    {
      "id": "gggggggggggggggggggggggggg",
      "section": { "id": "cccccccccccccccccccccccccc", "label": "credentials" },
      "type": "STRING", "label": "DUPLICATE", "value": "two"
    }
  ]
}`

func TestOnePasswordFetcher(t *testing.T) {
	t.Parallel()

	var gotArgs []string
	fetch := OnePassword("Example Vault", func(_ context.Context, args ...string) ([]byte, error) {
		gotArgs = args
		return []byte(itemJSON), nil
	})

	got, err := fetch(context.Background(), "example-app/local", []string{"DATABASE_URL", "API_TOKEN", "notesPlain"})
	if err != nil {
		t.Fatalf("fetch returned an error: %v", err)
	}
	want := map[string]string{
		"DATABASE_URL": "postgres://user:p'a$$@localhost/db",
		"API_TOKEN":    "token-1",
		"notesPlain":   "",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("fetch = %v, want %v", got, want)
	}

	wantArgs := []string{"item", "get", "example-app/local", "--vault", "Example Vault", "--format", "json", "--reveal"}
	if !reflect.DeepEqual(gotArgs, wantArgs) {
		t.Errorf("op args = %v, want %v", gotArgs, wantArgs)
	}
}

func TestOnePasswordFetcherErrors(t *testing.T) {
	t.Parallel()

	failure := errors.New("exit status 1")
	cases := []struct {
		name   string
		output string
		runErr error
		keys   []string
		want   string
	}{
		{name: "missing label", output: itemJSON, keys: []string{"NOT_THERE"}, want: `no field with the label "NOT_THERE"`},
		{name: "duplicate label", output: itemJSON, keys: []string{"DUPLICATE"}, want: "2 fields with the label"},
		{name: "not JSON", output: "[ERROR] not signed in", keys: []string{"A"}, want: "not a JSON object"},
		{name: "op failure", runErr: failure, keys: []string{"A"}, want: "exit status 1"},
	}
	for _, tc := range cases {
		fetch := OnePassword("Example Vault", func(context.Context, ...string) ([]byte, error) {
			return []byte(tc.output), tc.runErr
		})
		got, err := fetch(context.Background(), "example-app/local", tc.keys)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error = %v, want one that contains %q", tc.name, err, tc.want)
		}
		if got != nil {
			t.Errorf("%s: fetch returned values %v with an error", tc.name, got)
		}
		if err != nil && strings.Contains(err.Error(), "token-1") {
			t.Errorf("%s: the error has a secret value", tc.name)
		}
	}
}
