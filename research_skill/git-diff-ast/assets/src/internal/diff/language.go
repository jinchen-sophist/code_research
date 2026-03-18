// Package diff - language detection helpers.
package diff

import (
	"path/filepath"
	"strings"
)

// Language identifies a programming language.
type Language string

const (
	LangPython     Language = "python"
	LangJavaScript Language = "javascript"
	LangTypeScript Language = "typescript"
	LangGo         Language = "go"
	LangRust       Language = "rust"
	LangUnknown    Language = "unknown"
)

var extToLang = map[string]Language{
	".py":  LangPython,
	".js":  LangJavaScript,
	".mjs": LangJavaScript,
	".cjs": LangJavaScript,
	".jsx": LangJavaScript,
	".ts":  LangTypeScript,
	".tsx": LangTypeScript,
	".go":  LangGo,
	".rs":  LangRust,
}

// DetectLanguage maps a file path to a Language.
func DetectLanguage(path string) Language {
	ext := strings.ToLower(filepath.Ext(path))
	if lang, ok := extToLang[ext]; ok {
		return lang
	}
	return LangUnknown
}

// generatedPatterns are substrings that indicate auto-generated files.
var generatedPatterns = []string{
	".pb.go", "_pb2.py", ".min.js", ".min.css",
	".generated.", ".gen.", "bundle.js",
}

// IsGenerated returns true if the file path looks like an auto-generated file.
func IsGenerated(path string) bool {
	lower := strings.ToLower(path)
	for _, pat := range generatedPatterns {
		if strings.Contains(lower, pat) {
			return true
		}
	}
	return false
}
