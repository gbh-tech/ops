package helm

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"

	"gopkg.in/yaml.v3"
)

const hiddenValue = "(hidden)"

var (
	documentRe = regexp.MustCompile(`(?m)^---`)
	sourceRe   = regexp.MustCompile(`(?m)^# Source: .*\n`)
)

// hideSecretData replaces the values of each Secret. The other documents stay
// as helm printed them.
func hideSecretData(manifests []byte) ([]byte, error) {
	starts := []int{0}
	for _, match := range documentRe.FindAllIndex(manifests, -1) {
		if match[0] > 0 {
			starts = append(starts, match[0])
		}
	}
	starts = append(starts, len(manifests))

	var out bytes.Buffer
	for i := range len(starts) - 1 {
		document := manifests[starts[i]:starts[i+1]]
		var node yaml.Node
		if err := yaml.Unmarshal(document, &node); err != nil {
			// The error of the parser can have a part of a value.
			return nil, errors.New("the chart rendered a document that is not valid YAML; ops cannot hide its secrets")
		}
		// Decode resolves the aliases and the merge keys, which can hold values.
		var object any
		if node.Kind != 0 {
			if err := node.Decode(&object); err != nil {
				// Helm accepts a duplicate key, and Decode does not.
				if bytes.Contains(document, []byte("Secret")) {
					return nil, errors.New("the chart rendered a document that ops cannot decode; ops cannot hide its secrets")
				}
				out.Write(document)
				continue
			}
		}
		if !hide(object, false) {
			out.Write(document)
			continue
		}
		hidden, err := yaml.Marshal(object)
		if err != nil {
			return nil, fmt.Errorf("writing a Secret: %w", err)
		}
		out.WriteString("---\n")
		out.Write(sourceRe.Find(document))
		out.Write(hidden)
	}
	return out.Bytes(), nil
}

// hide reports whether the object is a Secret, or a list that has one. The
// items of a SecretList can omit their kind, so isSecret comes from the list.
func hide(object any, isSecret bool) bool {
	fields, ok := object.(map[string]any)
	if !ok {
		return false
	}
	found := false
	if items, ok := fields["items"].([]any); ok {
		for _, item := range items {
			found = hide(item, fields["kind"] == "SecretList") || found
		}
	}
	if fields["kind"] != "Secret" && !isSecret {
		return found
	}
	for _, name := range []string{"data", "stringData"} {
		value, ok := fields[name]
		if !ok {
			continue
		}
		values, ok := value.(map[string]any)
		if !ok {
			fields[name] = hiddenValue
			continue
		}
		for key := range values {
			values[key] = hiddenValue
		}
	}
	return true
}
