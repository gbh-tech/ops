package helm

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"

	"gopkg.in/yaml.v3"
)

const hiddenValue = "(hidden)"

var documentRe = regexp.MustCompile(`(?m)^---`)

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
		if !hide(&node) {
			out.Write(document)
			continue
		}
		hidden, err := yaml.Marshal(&node)
		if err != nil {
			return nil, fmt.Errorf("writing a Secret: %w", err)
		}
		out.WriteString("---\n")
		out.Write(hidden)
	}
	return out.Bytes(), nil
}

// hide reports whether it changed the node. It also reads the items of a List.
func hide(node *yaml.Node) bool {
	if node.Kind == yaml.DocumentNode || node.Kind == yaml.SequenceNode {
		changed := false
		for _, child := range node.Content {
			changed = hide(child) || changed
		}
		return changed
	}
	if items := field(node, "items"); items != nil && hide(items) {
		return true
	}
	if kind := field(node, "kind"); kind == nil || kind.Value != "Secret" {
		return false
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		if name := node.Content[i].Value; name != "data" && name != "stringData" {
			continue
		}
		values := node.Content[i+1]
		if values.Kind != yaml.MappingNode {
			// For example an alias of another field.
			node.Content[i+1] = hiddenNode()
			continue
		}
		for j := 1; j < len(values.Content); j += 2 {
			values.Content[j] = hiddenNode()
		}
	}
	return true
}

func hiddenNode() *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: hiddenValue}
}

func field(node *yaml.Node, name string) *yaml.Node {
	if node.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == name {
			return node.Content[i+1]
		}
	}
	return nil
}
