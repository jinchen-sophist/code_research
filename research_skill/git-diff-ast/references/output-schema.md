# Output Schema Reference

The `analyze_diff.py` script returns a JSON array of **unit change records**.

---

## Unit Change Record

```jsonc
{
  // ── Identity ───────────────────────────────────────────────────────────
  "file":           "src/auth/login.py",     // relative path in repo
  "language":       "python",                // detected language
  "confidence":     "high",                  // high | medium | low | error

  // ── Classification ────────────────────────────────────────────────────
  "unit_type":      "function",
  // Possible values:
  //   function    — standalone function / free function
  //   method      — function defined inside a class
  //   class       — class / struct / interface / impl block
  //   import      — import / use / include / require statement
  //   decorator   — function/class decorator (Python)
  //   type_alias  — type alias, interface, trait definition

  "change_type":    "modified",
  // Possible values:
  //   added          — unit exists in new version, not old
  //   removed        — unit exists in old version, not new
  //   modified       — body hash differs between old and new
  //   renamed        — same body hash, different qualified_name
  //   whitespace_only — only whitespace/formatting changed (filtered by default)

  // ── Location ──────────────────────────────────────────────────────────
  "line_range_before": [42, 67],  // [start, end] in old file, null if added
  "line_range_after":  [44, 70],  // [start, end] in new file, null if removed

  // ── Naming ────────────────────────────────────────────────────────────
  "signature":      "def validate_token(token, expiry)",
  // Human-readable. For methods includes params; for classes may include bases.

  "qualified_name": "AuthService.validate_token",
  // Dot-separated. Used for identity comparison across old/new.
  // For top-level functions: just the function name.
  // For methods: ClassName.method_name

  "parent_class":   "AuthService",  // null for top-level units

  // ── Content hashes ────────────────────────────────────────────────────
  "body_hash_before": "a3f9c1d2e4b8",  // MD5 prefix of normalized body; null if added
  "body_hash_after":  "7b2e5f8d1c4a",  // null if removed
  // Hashes are whitespace-normalized so formatting-only changes don't count.
}
```

---

## Error Record

When a file cannot be parsed, an error record is emitted instead:

```jsonc
{
  "file":       "src/legacy/old.py",
  "language":   "python",
  "confidence": "error",
  "error":      "SyntaxError: invalid syntax at line 103"
}
```

---

## Summary Statistics (render_summary output)

Not part of JSON output — produced by `--format summary`:

```
3 modified, 1 added, 2 removed syntactic unit(s)
Most common unit type: function (4)
Most-changed file: src/auth/login.py (4 units)
Parse errors in 1 file(s)
```

---

## Consuming the JSON output

Example: feed into an impact analysis tool:

```python
import json, subprocess

result = subprocess.run(
    ["python", "scripts/analyze_diff.py", "--diff", "-", "--format", "json"],
    input=diff_text, capture_output=True, text=True
)
units = json.loads(result.stdout)

modified_functions = [
    u for u in units
    if u["unit_type"] in ("function", "method")
    and u["change_type"] == "modified"
    and u["confidence"] in ("high", "medium")
]
```
