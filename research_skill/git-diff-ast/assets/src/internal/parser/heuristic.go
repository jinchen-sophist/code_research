// Package parser - regex heuristic fallback for unsupported languages.
package parser

import (
	"regexp"
	"strings"
)

// heuristicPattern pairs a unit type with a compiled regex.
// The regex must have a named group `name`.
type heuristicPattern struct {
	unitType UnitType
	re       *regexp.Regexp
}

var heuristicPatterns = []heuristicPattern{
	// Python / Ruby / Kotlin-style
	{UnitFunction, regexp.MustCompile(`(?m)^\s*(?:async\s+)?def\s+(?P<name>\w+)\s*\(`)},
	{UnitClass, regexp.MustCompile(`(?m)^\s*class\s+(?P<name>\w+)`)},
	// Go
	{UnitFunction, regexp.MustCompile(`(?m)^func\s+(?:\(\w+\s+\*?\w+\)\s+)?(?P<name>\w+)\s*\(`)},
	// Rust
	{UnitFunction, regexp.MustCompile(`(?m)^(?:pub\s+)?fn\s+(?P<name>\w+)`)},
	{UnitClass, regexp.MustCompile(`(?m)^(?:pub\s+)?(?:struct|enum|trait|impl)\s+(?P<name>\w+)`)},
	// JS/TS function keyword
	{UnitFunction, regexp.MustCompile(`(?m)^\s*(?:export\s+)?(?:async\s+)?function\s+(?P<name>\w+)\s*\(`)},
	// Imports (catch-all)
	{UnitImport, regexp.MustCompile(`(?m)^(?:import|require|use|include|from)\s+(?P<name>\S+)`)},
}

// HeuristicParser is a regex-based fallback that works on any language.
// Confidence for all returned units is ConfLow.
type HeuristicParser struct{}

// Extract scans source lines and returns units on changed lines.
func (HeuristicParser) Extract(
	source string,
	changedLines map[int]struct{},
) []RawUnit {

	lines := strings.Split(source, "\n")
	var units []RawUnit

	for lineIdx, line := range lines {
		lineNo := lineIdx + 1 // 1-based
		if _, changed := changedLines[lineNo]; !changed {
			continue
		}
		for _, pat := range heuristicPatterns {
			m := pat.re.FindStringSubmatch(line)
			if m == nil {
				continue
			}
			// Extract the `name` group
			name := ""
			for i, gname := range pat.re.SubexpNames() {
				if gname == "name" && i < len(m) {
					name = m[i]
					break
				}
			}
			if name == "" {
				name = strings.TrimSpace(line)
				if len(name) > 60 {
					name = name[:60]
				}
			}
			units = append(units, RawUnit{
				UnitType:      pat.unitType,
				Signature:     strings.TrimSpace(line),
				QualifiedName: name,
				LineRange:     LineRange{Start: lineNo, End: lineNo},
				BodyHash:      bodyHash(line),
			})
			break // one match per line
		}
	}
	return units
}
