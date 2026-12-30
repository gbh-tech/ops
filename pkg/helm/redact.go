package helm

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// minSecretLength keeps values such as "true" or "443" from hiding each line.
// A shorter value hides a line only when it is in quotes, as in a helm error.
const minSecretLength = 6

const hiddenLine = "(line hidden: it has a value of helm.secrets_files)\n"

// secretStrings returns the forms in which helm can print the values of a
// decrypted file.
func secretStrings(content []byte) ([]string, error) {
	var values any
	if err := yaml.Unmarshal(content, &values); err != nil {
		// The error of the parser can have a part of a value.
		return nil, fmt.Errorf("a decrypted secrets file is not valid YAML")
	}

	var out []string
	add := func(s string) {
		if len(s) >= minSecretLength {
			out = append(out, s)
		}
	}
	var walk func(any)
	walk = func(v any) {
		switch v := v.(type) {
		case map[string]any:
			for _, child := range v {
				walk(child)
			}
		case map[any]any:
			for _, child := range v {
				walk(child)
			}
		case []any:
			for _, child := range v {
				walk(child)
			}
		case nil:
		default:
			s := fmt.Sprint(v)
			if len(s) < minSecretLength {
				if s != "" {
					out = append(out, strconv.Quote(s))
				}
				return
			}
			add(base64.StdEncoding.EncodeToString([]byte(s)))
			for line := range strings.Lines(s) {
				line = strings.TrimSpace(line)
				add(line)
				quoted := strconv.Quote(line)
				add(quoted[1 : len(quoted)-1])
			}
		}
	}
	walk(values)
	return out, nil
}

// redactWriter hides each line that has a secret. It holds a line until its
// end, so a secret that arrives in two writes is also hidden.
type redactWriter struct {
	w       io.Writer
	secrets []string
	line    []byte
}

func (r *redactWriter) Write(p []byte) (int, error) {
	r.line = append(r.line, p...)
	for {
		end := bytes.IndexByte(r.line, '\n')
		if end < 0 {
			return len(p), nil
		}
		if err := r.writeLine(r.line[:end+1]); err != nil {
			return 0, err
		}
		r.line = r.line[end+1:]
	}
}

// Flush writes a last line that has no end.
func (r *redactWriter) Flush() error {
	line := r.line
	r.line = nil
	if len(line) == 0 {
		return nil
	}
	return r.writeLine(line)
}

func (r *redactWriter) writeLine(line []byte) error {
	for _, secret := range r.secrets {
		if bytes.Contains(line, []byte(secret)) {
			_, err := io.WriteString(r.w, hiddenLine)
			return err
		}
	}
	_, err := r.w.Write(line)
	return err
}
