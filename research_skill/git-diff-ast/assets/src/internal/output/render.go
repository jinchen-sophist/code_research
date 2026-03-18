// Package output renders Unit slices into various display formats.
package output

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/anthropic/git-diff-ast/internal/parser"
)

// Format is an output rendering format.
type Format string

const (
	FormatJSON     Format = "json"
	FormatMarkdown Format = "markdown"
	FormatTable    Format = "table"
	FormatSummary  Format = "summary"
)

// Render converts units to the requested format string.
func Render(units []parser.Unit, format Format) (string, error) {
	switch format {
	case FormatJSON:
		return renderJSON(units)
	case FormatMarkdown:
		return renderMarkdown(units), nil
	case FormatTable:
		return renderTable(units), nil
	case FormatSummary:
		return renderSummary(units), nil
	default:
		return "", fmt.Errorf("unknown format: %s", format)
	}
}

// ── JSON ─────────────────────────────────────────────────────────────────

func renderJSON(units []parser.Unit) (string, error) {
	if units == nil {
		units = []parser.Unit{}
	}
	b, err := json.MarshalIndent(units, "", "  ")
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// ── Markdown ──────────────────────────────────────────────────────────────

func renderMarkdown(units []parser.Unit) string {
	real, errors := splitErrors(units)
	if len(real) == 0 && len(errors) == 0 {
		return "_No syntactic unit changes detected._"
	}

	sort.Slice(real, func(i, j int) bool {
		if real[i].File != real[j].File {
			return real[i].File < real[j].File
		}
		return real[i].UnitType < real[j].UnitType
	})

	var sb strings.Builder
	sb.WriteString("| File | Unit | Type | Change | Conf |\n")
	sb.WriteString("|------|------|------|--------|------|\n")

	for _, u := range real {
		file := filepath.Base(u.File)
		sig := u.Signature
		if len(sig) > 60 {
			sig = sig[:57] + "..."
		}
		fmt.Fprintf(&sb, "| %s | `%s` | %s | %s | %s |\n",
			file, sig, u.UnitType, u.ChangeType, u.Confidence)
	}

	if len(errors) > 0 {
		sb.WriteString("\n**Parse errors:**\n")
		for _, e := range errors {
			fmt.Fprintf(&sb, "- `%s`: %s\n", e.File, e.Error)
		}
	}
	return sb.String()
}

// ── Table (plain text, aligned) ────────────────────────────────────────

func renderTable(units []parser.Unit) string {
	real, _ := splitErrors(units)
	if len(real) == 0 {
		return "No changes detected."
	}

	type row struct{ file, sig, typ, change string }
	rows := make([]row, len(real))
	for i, u := range real {
		sig := u.Signature
		if len(sig) > 50 {
			sig = sig[:47] + "..."
		}
		rows[i] = row{filepath.Base(u.File), sig, string(u.UnitType), string(u.ChangeType)}
	}

	w := [4]int{4, 4, 4, 6} // min widths for header
	for _, r := range rows {
		if l := len(r.file); l > w[0] {
			w[0] = l
		}
		if l := len(r.sig); l > w[1] {
			w[1] = l
		}
		if l := len(r.typ); l > w[2] {
			w[2] = l
		}
		if l := len(r.change); l > w[3] {
			w[3] = l
		}
	}

	fmtRow := func(f, s, t, c string) string {
		return fmt.Sprintf("%-*s  %-*s  %-*s  %-*s", w[0], f, w[1], s, w[2], t, w[3], c)
	}
	sep := strings.Repeat("-", w[0]+w[1]+w[2]+w[3]+6)

	var sb strings.Builder
	sb.WriteString(fmtRow("File", "Unit", "Type", "Change") + "\n")
	sb.WriteString(sep + "\n")
	for _, r := range rows {
		sb.WriteString(fmtRow(r.file, r.sig, r.typ, r.change) + "\n")
	}
	return sb.String()
}

// ── Summary ────────────────────────────────────────────────────────────

func renderSummary(units []parser.Unit) string {
	real, errors := splitErrors(units)
	// exclude whitespace-only
	var meaningful []parser.Unit
	for _, u := range real {
		if u.ChangeType != parser.ChangeWhitespaceOnly {
			meaningful = append(meaningful, u)
		}
	}

	if len(meaningful) == 0 && len(errors) == 0 {
		return "No syntactic unit changes detected."
	}

	changeCounts := map[parser.ChangeType]int{}
	typeCounts := map[parser.UnitType]int{}
	fileCounts := map[string]int{}

	for _, u := range meaningful {
		changeCounts[u.ChangeType]++
		typeCounts[u.UnitType]++
		fileCounts[u.File]++
	}

	var parts []string
	for _, ct := range []parser.ChangeType{
		parser.ChangeModified, parser.ChangeAdded,
		parser.ChangeRemoved, parser.ChangeRenamed,
	} {
		if n := changeCounts[ct]; n > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", n, ct))
		}
	}

	var sb strings.Builder
	sb.WriteString(strings.Join(parts, ", "))
	sb.WriteString(" syntactic unit(s)\n")

	if top, n := topKey(typeCounts); n > 0 {
		fmt.Fprintf(&sb, "Most common unit type : %s (%d)\n", top, n)
	}
	if top, n := topKey(fileCounts); n > 0 {
		fmt.Fprintf(&sb, "Most-changed file     : %s (%d units)\n", filepath.Base(top), n)
	}
	if len(errors) > 0 {
		fmt.Fprintf(&sb, "Parse errors in %d file(s)\n", len(errors))
	}
	return strings.TrimRight(sb.String(), "\n")
}

// ── Helpers ────────────────────────────────────────────────────────────

func splitErrors(units []parser.Unit) (real, errors []parser.Unit) {
	for _, u := range units {
		if u.Confidence == parser.ConfError {
			errors = append(errors, u)
		} else {
			real = append(real, u)
		}
	}
	return
}

func topKey[K comparable](m map[K]int) (K, int) {
	var topK K
	topN := 0
	for k, n := range m {
		if n > topN {
			topK, topN = k, n
		}
	}
	return topK, topN
}
