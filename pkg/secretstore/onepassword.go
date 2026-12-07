package secretstore

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
)

// Runner runs the 1Password CLI with args and returns its stdout.
type Runner func(ctx context.Context, args ...string) ([]byte, error)

// ExecOp runs the "op" binary. It captures stdout only. Stdin and stderr stay
// connected to the caller, so the sign-in prompt of the CLI still appears
// when ops runs inside a command substitution.
func ExecOp(ctx context.Context, args ...string) ([]byte, error) {
	path, err := exec.LookPath("op")
	if err != nil {
		return nil, errors.New("the 1Password CLI (\"op\") is not installed or not in PATH")
	}
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Stdin = os.Stdin
	cmd.Stderr = os.Stderr
	return cmd.Output()
}

// onePasswordItem is the part of the "op item get --format json" output that
// ops reads.
type onePasswordItem struct {
	Fields []onePasswordField `json:"fields"`
}

type onePasswordField struct {
	Label string `json:"label"`
	// Value is absent in the JSON for an empty field.
	Value string `json:"value"`
}

// OnePassword returns a Fetcher that reads from a 1Password vault. The secret
// ID is the title of an item, and each key is the label of a field of that
// item. One "op item get" call reads all the fields of an item.
func OnePassword(vault string, run Runner) Fetcher {
	return func(ctx context.Context, secretID string, keys []string) (map[string]string, error) {
		out, err := run(ctx, "item", "get", secretID, "--vault", vault, "--format", "json", "--reveal")
		if err != nil {
			return nil, fmt.Errorf("reading the 1Password item %q in the vault %q: %w", secretID, vault, err)
		}
		return parseOnePasswordItem(out, secretID, keys)
	}
}

// parseOnePasswordItem returns the value of the field with each label in
// keys. A label that no field has, or that more than one field has, is an
// error: ops cannot tell which value the app expects.
func parseOnePasswordItem(data []byte, secretID string, keys []string) (map[string]string, error) {
	var item onePasswordItem
	if err := json.Unmarshal(data, &item); err != nil {
		return nil, fmt.Errorf("the 1Password item %q is not a JSON object: %w", secretID, err)
	}

	values := map[string]string{}
	count := map[string]int{}
	for _, field := range item.Fields {
		values[field.Label] = field.Value
		count[field.Label]++
	}

	result := make(map[string]string, len(keys))
	for _, key := range keys {
		switch count[key] {
		case 0:
			return nil, fmt.Errorf("the 1Password item %q has no field with the label %q", secretID, key)
		case 1:
			result[key] = values[key]
		default:
			return nil, fmt.Errorf(
				"the 1Password item %q has %d fields with the label %q; give each field a different label",
				secretID, count[key], key,
			)
		}
	}
	return result, nil
}
