// Package parser defines the shared Unit type and parser interface.
package parser

// UnitType categorises a syntactic unit.
type UnitType string

const (
	UnitFunction  UnitType = "function"
	UnitMethod    UnitType = "method"
	UnitClass     UnitType = "class"
	UnitImport    UnitType = "import"
	UnitTypeAlias UnitType = "type_alias"
)

// ChangeType describes how a unit changed between old and new.
type ChangeType string

const (
	ChangeAdded          ChangeType = "added"
	ChangeRemoved        ChangeType = "removed"
	ChangeModified       ChangeType = "modified"
	ChangeRenamed        ChangeType = "renamed"
	ChangeWhitespaceOnly ChangeType = "whitespace_only"
)

// Confidence indicates how reliable the parser result is.
type Confidence string

const (
	ConfHigh   Confidence = "high"
	ConfMedium Confidence = "medium"
	ConfLow    Confidence = "low"
	ConfError  Confidence = "error"
)

// LineRange is an inclusive [start, end] 1-based line range.
type LineRange struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

// Unit is a single changed syntactic unit record.
type Unit struct {
	File            string     `json:"file"`
	Language        string     `json:"language"`
	Confidence      Confidence `json:"confidence"`
	UnitType        UnitType   `json:"unit_type"`
	ChangeType      ChangeType `json:"change_type"`
	Signature       string     `json:"signature"`
	QualifiedName   string     `json:"qualified_name"`
	ParentClass     string     `json:"parent_class,omitempty"`
	LineRangeBefore *LineRange `json:"line_range_before,omitempty"`
	LineRangeAfter  *LineRange `json:"line_range_after,omitempty"`
	BodyHashBefore  string     `json:"body_hash_before,omitempty"`
	BodyHashAfter   string     `json:"body_hash_after,omitempty"`
	Error           string     `json:"error,omitempty"`
}

// rawUnit is an intermediate struct used inside parsers (before diff comparison).
type RawUnit struct {
	UnitType      UnitType
	Signature     string
	QualifiedName string
	ParentClass   string
	LineRange     LineRange
	BodyHash      string
}

// MergeUnits reconciles old and new RawUnit slices into final Unit records.
// file and language are injected into every record.
func MergeUnits(file, language string, conf Confidence,
	newUnits, oldUnits []RawUnit) []Unit {

	newByName := make(map[string]RawUnit, len(newUnits))
	for _, u := range newUnits {
		newByName[u.QualifiedName] = u
	}
	oldByName := make(map[string]RawUnit, len(oldUnits))
	for _, u := range oldUnits {
		oldByName[u.QualifiedName] = u
	}

	var results []Unit

	// New-side units: added / modified / whitespace_only
	for _, u := range newUnits {
		old, existed := oldByName[u.QualifiedName]
		var ct ChangeType
		switch {
		case !existed:
			ct = ChangeAdded
		case u.BodyHash != old.BodyHash:
			ct = ChangeModified
		default:
			ct = ChangeWhitespaceOnly
		}

		r := Unit{
			File:          file,
			Language:      language,
			Confidence:    conf,
			UnitType:      u.UnitType,
			ChangeType:    ct,
			Signature:     u.Signature,
			QualifiedName: u.QualifiedName,
			ParentClass:   u.ParentClass,
			LineRangeAfter: &LineRange{
				Start: u.LineRange.Start,
				End:   u.LineRange.End,
			},
			BodyHashAfter: u.BodyHash,
		}
		if existed {
			r.LineRangeBefore = &LineRange{Start: old.LineRange.Start, End: old.LineRange.End}
			r.BodyHashBefore = old.BodyHash
		}
		results = append(results, r)
	}

	// Old-side only: removed
	for _, u := range oldUnits {
		if _, exists := newByName[u.QualifiedName]; !exists {
			results = append(results, Unit{
				File:          file,
				Language:      language,
				Confidence:    conf,
				UnitType:      u.UnitType,
				ChangeType:    ChangeRemoved,
				Signature:     u.Signature,
				QualifiedName: u.QualifiedName,
				ParentClass:   u.ParentClass,
				LineRangeBefore: &LineRange{
					Start: u.LineRange.Start,
					End:   u.LineRange.End,
				},
				BodyHashBefore: u.BodyHash,
			})
		}
	}

	return results
}
