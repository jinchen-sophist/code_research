// Package parser - tree-sitter based AST parser for all supported languages.
package parser

import (
	"context"
	"crypto/md5"
	"fmt"
	"strings"

	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/golang"
	"github.com/smacker/go-tree-sitter/javascript"
	"github.com/smacker/go-tree-sitter/python"
	"github.com/smacker/go-tree-sitter/rust"
	"github.com/smacker/go-tree-sitter/typescript/tsx"
	"github.com/smacker/go-tree-sitter/typescript/typescript"
)

// nodeConfig maps a tree-sitter node type to a skill UnitType and the
// child field name that holds the identifier. Empty nameField means use
// the node's own text (truncated).
type nodeConfig struct {
	tsType    string
	unitType  UnitType
	nameField string // tree-sitter field name for identifier child
}

var langConfigs = map[string][]nodeConfig{
	"python": {
		{"function_definition", UnitFunction, "name"},
		{"async_function_definition", UnitFunction, "name"},
		{"class_definition", UnitClass, "name"},
		{"import_statement", UnitImport, ""},
		{"import_from_statement", UnitImport, ""},
	},
	"javascript": {
		{"function_declaration", UnitFunction, "name"},
		{"method_definition", UnitMethod, "name"},
		{"class_declaration", UnitClass, "name"},
		{"import_statement", UnitImport, ""},
	},
	"typescript": {
		{"function_declaration", UnitFunction, "name"},
		{"method_definition", UnitMethod, "name"},
		{"class_declaration", UnitClass, "name"},
		{"interface_declaration", UnitTypeAlias, "name"},
		{"type_alias_declaration", UnitTypeAlias, "name"},
		{"import_statement", UnitImport, ""},
	},
	"go": {
		{"function_declaration", UnitFunction, "name"},
		{"method_declaration", UnitMethod, "name"},
		{"type_declaration", UnitTypeAlias, ""},
		{"import_declaration", UnitImport, ""},
	},
	"rust": {
		{"function_item", UnitFunction, "name"},
		{"impl_item", UnitClass, "type"},
		{"struct_item", UnitClass, "name"},
		{"enum_item", UnitClass, "name"},
		{"trait_item", UnitTypeAlias, "name"},
		{"use_declaration", UnitImport, ""},
	},
}

func languageGrammar(lang string) *sitter.Language {
	switch lang {
	case "python":
		return python.GetLanguage()
	case "javascript":
		return javascript.GetLanguage()
	case "typescript":
		return typescript.GetLanguage()
	case "tsx":
		return tsx.GetLanguage()
	case "go":
		return golang.GetLanguage()
	case "rust":
		return rust.GetLanguage()
	}
	return nil
}

// bodyHash returns a short MD5 fingerprint of whitespace-normalised text.
func bodyHash(text string) string {
	normalised := strings.Join(strings.Fields(text), " ")
	sum := md5.Sum([]byte(normalised))
	return fmt.Sprintf("%x", sum[:6])
}

// TreeSitterParser extracts changed syntactic units using tree-sitter.
type TreeSitterParser struct{}

// Extract parses source for a given language and returns units whose line
// range intersects changedLines.
func (TreeSitterParser) Extract(
	source string,
	changedLines map[int]struct{},
	lang string,
) ([]RawUnit, error) {

	grammar := languageGrammar(lang)
	if grammar == nil {
		return nil, fmt.Errorf("unsupported language: %s", lang)
	}
	configs, ok := langConfigs[lang]
	if !ok {
		return nil, fmt.Errorf("no node config for language: %s", lang)
	}

	p := sitter.NewParser()
	p.SetLanguage(grammar)

	src := []byte(source)
	tree, err := p.ParseCtx(context.Background(), nil, src)
	if err != nil {
		return nil, fmt.Errorf("parse error: %w", err)
	}
	defer tree.Close()

	// Build a set of configured node types for fast lookup.
	typeToConfig := make(map[string]nodeConfig, len(configs))
	for _, c := range configs {
		typeToConfig[c.tsType] = c
	}

	var units []RawUnit
	var walk func(n *sitter.Node)
	walk = func(n *sitter.Node) {
		if cfg, matched := typeToConfig[n.Type()]; matched {
			// tree-sitter rows are 0-based; convert to 1-based
			startLine := int(n.StartPoint().Row) + 1
			endLine := int(n.EndPoint().Row) + 1

			// Check intersection with changed lines
			intersects := false
			for i := startLine; i <= endLine; i++ {
				if _, hit := changedLines[i]; hit {
					intersects = true
					break
				}
			}

			if intersects {
				name := nodeName(n, cfg.nameField, src)
				body := string(src[n.StartByte():n.EndByte()])
				units = append(units, RawUnit{
					UnitType:      cfg.unitType,
					Signature:     name,
					QualifiedName: name,
					LineRange:     LineRange{Start: startLine, End: endLine},
					BodyHash:      bodyHash(body),
				})
			}
		}
		for i := 0; i < int(n.ChildCount()); i++ {
			walk(n.Child(i))
		}
	}
	walk(tree.RootNode())

	return units, nil
}

// nodeName extracts the identifier from a node using the named field, or
// falls back to the first line of the node's text.
func nodeName(n *sitter.Node, field string, src []byte) string {
	if field != "" {
		child := n.ChildByFieldName(field)
		if child != nil {
			return string(src[child.StartByte():child.EndByte()])
		}
	}
	// Fallback: first 80 chars of node text, first line only
	text := string(src[n.StartByte():n.EndByte()])
	if idx := strings.IndexByte(text, '\n'); idx >= 0 {
		text = text[:idx]
	}
	if len(text) > 80 {
		text = text[:80]
	}
	return strings.TrimSpace(text)
}
