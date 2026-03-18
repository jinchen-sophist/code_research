---
name: git-diff-ast
description: >
  Analyze git commits or diffs to extract changed syntactic units (functions,
  classes, methods, imports) using AST parsing rather than raw line diffs.
  Use this skill whenever the user wants to know *what logical code units changed*
  in a commit or diff — not just which lines changed. Triggers include: "what
  functions changed in this commit", "show me the semantic diff", "which methods
  were modified", "AST diff", "syntactic unit diff", "what logic changed between
  commits", "affected functions", "changed classes", "diff this PR semantically".
  Also use when the user wants downstream impact analysis and needs structured
  change data as input. Always prefer this skill over raw `git diff` when the
  goal is code understanding rather than patch application.
---

# git-diff-ast

Extract **which functions / classes / methods / imports actually changed** from
a git diff, using real AST parsing. Produces structured, language-aware output
instead of raw line numbers.

**Supported languages (high confidence):** Python, JavaScript, TypeScript, Go, Rust  
**Other languages:** regex heuristic fallback (confidence: low)

---

## Binary Setup

The skill ships a precompiled Linux amd64 binary at `assets/git-diff-ast`.

**Check if it works on your platform first:**
```bash
./assets/git-diff-ast --version
```

**If it doesn't (macOS, Windows/WSL, different arch) — rebuild from source:**
```bash
bash scripts/build.sh
# Requires Go 1.21+  →  https://go.dev/dl/
```

The source lives at `assets/src/`. The build script outputs back to
`assets/git-diff-ast` so all commands below keep working unchanged.

---

## Quick Reference

```
BIN=./assets/git-diff-ast

# Analyze a single commit
$BIN commit <sha>

# Analyze a commit range
$BIN commit <sha_a> <sha_b>

# Analyze staged changes
$BIN staged

# Analyze a diff file or stdin
$BIN analyze --file my.patch
git diff HEAD~3..HEAD | $BIN analyze

# Output formats
$BIN commit <sha> --format json        # machine-readable
$BIN commit <sha> --format table       # plain-text aligned
$BIN commit <sha> --format summary     # one-line stats
$BIN commit <sha>                      # default: markdown table

# Filtering
$BIN commit <sha> --filter function,method   # only functions & methods
$BIN commit <sha> --no-whitespace            # skip formatting-only changes
$BIN commit <sha> --no-generated             # skip *.pb.go, *.min.js etc.

# Write to file
$BIN commit <sha> --format json --out units.json
```

---

## Step-by-Step Workflow

### 1. Verify the binary
```bash
./assets/git-diff-ast --version
# If it fails → run:  bash scripts/build.sh
```

### 2. Run analysis

**Single commit** (most common):
```bash
./assets/git-diff-ast commit <sha>
```

**Commit range** (e.g. a PR's base..head):
```bash
./assets/git-diff-ast commit <base_sha> <head_sha>
```

**Staged changes** (pre-commit review):
```bash
./assets/git-diff-ast staged
```

**From an existing diff/patch file:**
```bash
./assets/git-diff-ast analyze --file path/to/changes.patch
```

### 3. Choose output format

| Format | Use for |
|--------|---------|
| `markdown` | Default, human review in chat |
| `json` | Downstream tooling, impact analysis |
| `table` | Terminal display, copy-paste |
| `summary` | Quick stats, commit messages |

### 4. Interpret results

Key fields in each record:
- **unit_type**: `function` / `class` / `method` / `import` / `type_alias`
- **change_type**: `added` / `removed` / `modified` / `renamed` / `whitespace_only`
- **confidence**: `high` (tree-sitter) / `low` (heuristic) / `error` (parse failed)
- **signature**: human-readable name + params
- **line_range_before / after**: exact location in old/new file

See `references/output-schema.md` for the complete JSON field spec.

---

## Edge Cases

| Situation | Behaviour |
|-----------|-----------|
| Binary files | Skipped automatically |
| Auto-generated files | Pass `--no-generated` to skip |
| Unsupported language | Regex heuristic, `confidence: low` |
| Parse error on a file | Error record emitted, other files continue |
| Whitespace-only change | Tagged `whitespace_only`; filtered by `--no-whitespace` |
| Merge commit | `git show` diffs against first parent by default |
| Renamed function (same body) | Detected via body hash; tagged `change_type: renamed` |

---

## Common Pitfalls

1. **Wrong platform binary** — always run `./assets/git-diff-ast --version` first;
   if it segfaults or gives "exec format error", run `bash scripts/build.sh`.

2. **Empty output on a large commit** — the diff may contain only binary or
   generated files. Try `--no-generated` flag off (default) to confirm.

3. **`confidence: low` on Go/Rust files** — means tree-sitter grammar wasn't
   compiled into the binary. This shouldn't happen with the provided binary,
   but if you rebuilt from source, ensure CGO is enabled (`CGO_ENABLED=1`).

4. **Methods showing as `function`** — this happens in Python when the class
   boundary isn't in the diff context. The parent class is resolved from the
   AST of the reconstructed source, not the full file. Pass `--repo .` in a
   future version to resolve this.

---

## Files Reference

```
git-diff-ast/
├── SKILL.md                      ← this file
├── assets/
│   ├── git-diff-ast              ← precompiled Linux amd64 binary
│   └── src/                      ← Go source (rebuild with scripts/build.sh)
│       ├── cmd/git-diff-ast/
│       │   └── main.go           ← CLI entry point (urfave/cli v2)
│       ├── internal/
│       │   ├── diff/             ← unified diff parser + language detection
│       │   ├── parser/           ← tree-sitter + heuristic + MergeUnits
│       │   └── output/           ← JSON / markdown / table / summary renderers
│       └── go.mod
├── scripts/
│   └── build.sh                  ← cross-compile helper
└── references/
    └── output-schema.md          ← full JSON field documentation
```
