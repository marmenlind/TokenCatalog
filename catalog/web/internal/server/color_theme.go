package server

import (
	"encoding/json"
	"maps"
	"strings"

	"github.com/marmenlind/TokenCatalog/forge/material"
	"github.com/marmenlind/TokenCatalog/source/dtcg"
	"github.com/marmenlind/TokenCatalog/source/publish"
)

// Lindstruct uses the captured 3P component mappings with generated colors.
// The publication and its original context labels remain unchanged.
func capturedContext(context map[string]string) map[string]string {
	if context["Audience"] != "Lindstruct" {
		return context
	}
	result := maps.Clone(context)
	result["Audience"] = "3P"
	return result
}

// Generated roles are literals. Component references retain their path up to
// the generated role, without claiming its old captured palette dependency.
func lindstructValue(name string, value publish.TokenValueView, colors map[string]string) (publish.TokenValueView, bool) {
	var fields map[string]json.RawMessage
	if json.Unmarshal(value.Value, &fields) != nil || fields["color"] == nil {
		return value, false
	}
	generated := func(hex string, refs []publish.TokenReference) (publish.TokenValueView, bool) {
		value.Value, value.References = material.SourceColor(hex), refs
		value.ContextLabels = append([]string(nil), value.ContextLabels...)
		for i, label := range value.ContextLabels {
			if strings.HasPrefix(label, "Audience:") {
				value.ContextLabels[i] = "Audience: Lindstruct"
			}
		}
		return value, true
	}
	if hex, ok := colors[name]; ok {
		return generated(hex, nil)
	}
	var resolve func([]publish.TokenReference) (string, []publish.TokenReference)
	resolve = func(refs []publish.TokenReference) (string, []publish.TokenReference) {
		if len(refs) != 1 {
			return "", refs
		}
		ref := refs[0]
		if hex, ok := colors[ref.Name]; ok {
			return hex, []publish.TokenReference{{Name: ref.Name}}
		}
		if hex, children := resolve(ref.References); hex != "" {
			ref.References = children
			return hex, []publish.TokenReference{ref}
		}
		return "", refs
	}
	if hex, refs := resolve(value.References); hex != "" {
		return generated(hex, refs)
	}
	return value, false
}

func lindstructDocument(document dtcg.Node, context map[string]string) {
	colors := material.Colors(context["Theme"], context["Contrast"])
	for name, node := range dtcg.NamedNodes(document) {
		if hex, ok := colors[name]; ok {
			node["$type"] = "color"
			node["$value"] = material.DTCGColor(hex)
		}
	}
	if extensions, ok := document["$extensions"].(map[string]any); ok {
		if metadata, ok := extensions["dev.tokencatalog.export"].(map[string]any); ok {
			metadata["context"] = context
			metadata["theme"] = lindstructMetadata(context)
		}
	}
}

func lindstructMetadata(context map[string]string) map[string]any {
	return map[string]any{"name": "Lindstruct", "generated": true, "version": material.Version(), "mode": context["Theme"], "contrast": context["Contrast"], "sourceContext": capturedContext(context)}
}
