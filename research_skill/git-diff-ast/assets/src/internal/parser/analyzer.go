// Package parser - top-level analyzer that routes to the right parser.
package parser

import (
	"github.com/anthropic/git-diff-ast/internal/diff"
)

// Analyzer orchestrates diff parsing: detects language, picks parser,
// reconciles old/new units into final change records.
type Analyzer struct {
	ts        TreeSitterParser
	heuristic HeuristicParser
}

// NewAnalyzer creates an Analyzer.
func NewAnalyzer() *Analyzer {
	return &Analyzer{}
}

// AnalyzeOptions controls filtering behaviour.
type AnalyzeOptions struct {
	SkipGenerated   bool
	SkipWhitespace  bool
	FilterUnitTypes map[UnitType]struct{} // nil = all
}

// Analyze processes a slice of FileDiffs and returns all changed units.
func (a *Analyzer) Analyze(files []diff.FileDiff, opts AnalyzeOptions) []Unit {
	var results []Unit
	for _, f := range files {
		if f.Status == diff.StatusBinary {
			continue
		}
		if opts.SkipGenerated && diff.IsGenerated(f.Path) {
			continue
		}
		units, err := a.analyzeFile(f)
		if err != nil {
			results = append(results, Unit{
				File:       f.Path,
				Language:   string(diff.DetectLanguage(f.Path)),
				Confidence: ConfError,
				Error:      err.Error(),
			})
			continue
		}
		for _, u := range units {
			if opts.SkipWhitespace && u.ChangeType == ChangeWhitespaceOnly {
				continue
			}
			if opts.FilterUnitTypes != nil {
				if _, ok := opts.FilterUnitTypes[u.UnitType]; !ok {
					continue
				}
			}
			results = append(results, u)
		}
	}
	return results
}

func (a *Analyzer) analyzeFile(f diff.FileDiff) ([]Unit, error) {
	lang := diff.DetectLanguage(f.Path)
	newSrc, oldSrc := f.ReconstructSources()
	newChanged := f.NewChangedLines()
	oldChanged := f.OldChangedLines()

	switch lang {
	case diff.LangPython, diff.LangJavaScript, diff.LangTypeScript,
		diff.LangGo, diff.LangRust:
		return a.analyzeWithTreeSitter(f.Path, string(lang), newSrc, oldSrc, newChanged, oldChanged)
	default:
		return a.analyzeWithHeuristic(f.Path, string(lang), newSrc, oldSrc, newChanged, oldChanged), nil
	}
}

func (a *Analyzer) analyzeWithTreeSitter(
	path, lang, newSrc, oldSrc string,
	newChanged, oldChanged map[int]struct{},
) ([]Unit, error) {

	var newUnits, oldUnits []RawUnit
	var err error

	if len(newChanged) > 0 {
		newUnits, err = a.ts.Extract(newSrc, newChanged, lang)
		if err != nil {
			// Fall back to heuristic on parse failure
			return a.analyzeWithHeuristic(path, lang, newSrc, oldSrc, newChanged, oldChanged), nil
		}
	}
	if len(oldChanged) > 0 {
		oldUnits, err = a.ts.Extract(oldSrc, oldChanged, lang)
		if err != nil {
			oldUnits = nil // partial results OK
		}
	}

	return MergeUnits(path, lang, ConfHigh, newUnits, oldUnits), nil
}

func (a *Analyzer) analyzeWithHeuristic(
	path, lang, newSrc, oldSrc string,
	newChanged, oldChanged map[int]struct{},
) []Unit {

	var newUnits, oldUnits []RawUnit
	if len(newChanged) > 0 {
		newUnits = a.heuristic.Extract(newSrc, newChanged)
	}
	if len(oldChanged) > 0 {
		oldUnits = a.heuristic.Extract(oldSrc, oldChanged)
	}
	units := MergeUnits(path, lang, ConfLow, newUnits, oldUnits)

	// Downgrade lang label to "unknown" for heuristic path on non-detected languages
	if diff.Language(lang) == diff.LangUnknown {
		for i := range units {
			units[i].Language = "unknown"
		}
	}
	return units
}
