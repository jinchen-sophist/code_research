// Package diff parses unified diff text into structured per-file records.
package diff

import (
	"bufio"
	"strings"
)

// Status represents the change status of a file.
type Status string

const (
	StatusAdded    Status = "added"
	StatusRemoved  Status = "removed"
	StatusModified Status = "modified"
	StatusRenamed  Status = "renamed"
	StatusBinary   Status = "binary"
)

// Hunk is a single @@ ... @@ block from a unified diff.
type Hunk struct {
	OldStart int
	OldCount int
	NewStart int
	NewCount int
	Lines    []string // raw diff lines including +/-/space prefix
}

// FileDiff holds all the parsed information for a single file in the diff.
type FileDiff struct {
	Path    string // post-rename path (always set)
	OldPath string // non-empty only for renames
	Status  Status
	Hunks   []Hunk
	Raw     string
}

// OldChangedLines returns the set of 1-based line numbers in the OLD file
// that were touched (removed or context) by this diff.
func (f *FileDiff) OldChangedLines() map[int]struct{} {
	return changedLines(f.Hunks, false)
}

// NewChangedLines returns the set of 1-based line numbers in the NEW file
// that were touched (added or context) by this diff.
func (f *FileDiff) NewChangedLines() map[int]struct{} {
	return changedLines(f.Hunks, true)
}

func changedLines(hunks []Hunk, isNew bool) map[int]struct{} {
	out := make(map[int]struct{})
	for _, h := range hunks {
		oldCur := h.OldStart
		newCur := h.NewStart
		for _, line := range h.Lines {
			if len(line) == 0 {
				continue
			}
			switch line[0] {
			case '-':
				if !isNew {
					out[oldCur] = struct{}{}
				}
				oldCur++
			case '+':
				if isNew {
					out[newCur] = struct{}{}
				}
				newCur++
			default: // context line
				oldCur++
				newCur++
			}
		}
	}
	return out
}

// ReconstructSources rebuilds the old and new file text from hunk lines.
// Useful when the full file is not available from the repo.
func (f *FileDiff) ReconstructSources() (newSrc, oldSrc string) {
	var newLines, oldLines []string
	for _, h := range f.Hunks {
		for _, line := range h.Lines {
			if len(line) == 0 {
				continue
			}
			switch line[0] {
			case '+':
				newLines = append(newLines, line[1:])
			case '-':
				oldLines = append(oldLines, line[1:])
			default:
				newLines = append(newLines, line[1:])
				oldLines = append(oldLines, line[1:])
			}
		}
	}
	return strings.Join(newLines, "\n"), strings.Join(oldLines, "\n")
}

// SplitByFile parses a unified diff string and returns one FileDiff per file.
func SplitByFile(diffText string) []FileDiff {
	var results []FileDiff
	var cur *FileDiff
	var curHunk *Hunk
	var rawBuf strings.Builder

	flushHunk := func() {
		if curHunk != nil && cur != nil {
			cur.Hunks = append(cur.Hunks, *curHunk)
			curHunk = nil
		}
	}
	flushFile := func() {
		flushHunk()
		if cur != nil {
			cur.Raw = rawBuf.String()
			results = append(results, *cur)
			cur = nil
			rawBuf.Reset()
		}
	}

	scanner := bufio.NewScanner(strings.NewReader(diffText))
	for scanner.Scan() {
		line := scanner.Text()
		rawBuf.WriteString(line + "\n")

		// New file header
		if strings.HasPrefix(line, "diff --git ") {
			flushFile()
			parts := strings.SplitN(line, " b/", 2)
			path := ""
			if len(parts) == 2 {
				path = parts[1]
			}
			cur = &FileDiff{Path: path, Status: StatusModified}
			continue
		}

		if cur == nil {
			continue
		}

		switch {
		case strings.HasPrefix(line, "Binary files"):
			cur.Status = StatusBinary
		case strings.HasPrefix(line, "new file mode"):
			cur.Status = StatusAdded
		case strings.HasPrefix(line, "deleted file mode"):
			cur.Status = StatusRemoved
		case strings.HasPrefix(line, "rename from "):
			cur.OldPath = strings.TrimPrefix(line, "rename from ")
			cur.Status = StatusRenamed
		case strings.HasPrefix(line, "rename to "):
			cur.Path = strings.TrimPrefix(line, "rename to ")
		case strings.HasPrefix(line, "@@ "):
			flushHunk()
			h := parseHunkHeader(line)
			curHunk = &h
		default:
			if curHunk != nil && len(line) > 0 {
				prefix := line[0]
				if prefix == '+' || prefix == '-' || prefix == ' ' || prefix == '\\' {
					curHunk.Lines = append(curHunk.Lines, line)
				}
			}
		}
	}
	flushFile()
	return results
}

// parseHunkHeader parses "@@ -a,b +c,d @@ ..." into a Hunk header.
func parseHunkHeader(line string) Hunk {
	h := Hunk{OldCount: 1, NewCount: 1}
	// Extract the @@ -a,b +c,d @@ portion
	end := strings.Index(line[3:], "@@")
	if end < 0 {
		return h
	}
	header := strings.TrimSpace(line[3 : end+3])
	parts := strings.Fields(header)
	for _, p := range parts {
		if strings.HasPrefix(p, "-") {
			parseRange(p[1:], &h.OldStart, &h.OldCount)
		} else if strings.HasPrefix(p, "+") {
			parseRange(p[1:], &h.NewStart, &h.NewCount)
		}
	}
	return h
}

func parseRange(s string, start, count *int) {
	if idx := strings.Index(s, ","); idx >= 0 {
		parseInt(s[:idx], start)
		parseInt(s[idx+1:], count)
	} else {
		parseInt(s, start)
		*count = 1
	}
}

func parseInt(s string, out *int) {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			break
		}
		n = n*10 + int(c-'0')
	}
	*out = n
}
