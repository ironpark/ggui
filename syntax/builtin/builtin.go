// Package builtin supplies ggui's embedded 18-language tree-sitter syntax
// highlighter, compiled ahead-of-time from official tree-sitter grammars via
// goccy/wasm2go with zero CGO and zero external Wasm runtime dependencies.
//
// Importing this package has no init() side effects and does not change any
// global defaults. Opt in by passing builtin.Registry() to syntax.WithRegistry
// or ui.CodeBlock.Syntax.
package builtin

import (
	"embed"
	"path"
	"slices"
	"strings"
	"sync"

	"github.com/ironpark/ggui/syntax"
)

//go:generate sh internal/tsgen/build.sh

//go:embed queries
var queryFS embed.FS

// LanguageID identifies a compiled grammar inside the static tswasm module.
// IDs match shim_lang() in internal/tsgen/shim.c.
type LanguageID int32

const (
	LangGo LanguageID = iota
	LangRust
	LangPython
	LangJavaScript
	LangTypeScript
	LangTSX
	LangJSON
	LangYAML
	LangTOML
	LangSQL
	LangBash
	LangCSS
	LangHTML
	LangC
	LangCPP
	LangMarkdown
	LangMarkdownInline
	LangDiff
	langCount
)

// LanguageInfo describes one built-in language grammar.
type LanguageInfo struct {
	ID           LanguageID
	Key          string // directory under queries/ and canonical alias
	Meta         syntax.LanguageMetadata
	Aliases      []string
	Extensions   []string // lowercase with leading dot
	Filenames    []string // lowercase exact basenames
	Shebangs     []string // interpreter basenames matched on #! first line
	InternalOnly bool     // reachable via language injection only (e.g. markdown_inline)
}

var catalog = [langCount]LanguageInfo{
	LangGo: {
		ID:         LangGo,
		Key:        "go",
		Meta:       syntax.LanguageMetadata{Name: "Go", Comment: "// ", TabSize: 4},
		Aliases:    []string{"go", "golang"},
		Extensions: []string{".go"},
	},
	LangRust: {
		ID:         LangRust,
		Key:        "rust",
		Meta:       syntax.LanguageMetadata{Name: "Rust", Comment: "// ", TabSize: 4},
		Aliases:    []string{"rust", "rs"},
		Extensions: []string{".rs"},
	},
	LangPython: {
		ID:         LangPython,
		Key:        "python",
		Meta:       syntax.LanguageMetadata{Name: "Python", Comment: "# ", TabSize: 4},
		Aliases:    []string{"python", "py", "py3", "python3"},
		Extensions: []string{".py", ".pyi", ".pyw"},
		Shebangs:   []string{"python", "python3", "python2"},
	},
	LangJavaScript: {
		ID:         LangJavaScript,
		Key:        "javascript",
		Meta:       syntax.LanguageMetadata{Name: "JavaScript", Comment: "// ", TabSize: 2},
		Aliases:    []string{"javascript", "js", "jsx", "mjs", "cjs"},
		Extensions: []string{".js", ".jsx", ".mjs", ".cjs"},
		Shebangs:   []string{"node", "nodejs", "deno", "bun"},
	},
	LangTypeScript: {
		ID:         LangTypeScript,
		Key:        "typescript",
		Meta:       syntax.LanguageMetadata{Name: "TypeScript", Comment: "// ", TabSize: 2},
		Aliases:    []string{"typescript", "ts", "mts", "cts"},
		Extensions: []string{".ts", ".mts", ".cts"},
	},
	LangTSX: {
		ID:         LangTSX,
		Key:        "tsx",
		Meta:       syntax.LanguageMetadata{Name: "TSX", Comment: "// ", TabSize: 2},
		Aliases:    []string{"tsx"},
		Extensions: []string{".tsx"},
	},
	LangJSON: {
		ID:         LangJSON,
		Key:        "json",
		Meta:       syntax.LanguageMetadata{Name: "JSON", TabSize: 2},
		Aliases:    []string{"json", "jsonc"},
		Extensions: []string{".json", ".jsonc"},
	},
	LangYAML: {
		ID:         LangYAML,
		Key:        "yaml",
		Meta:       syntax.LanguageMetadata{Name: "YAML", Comment: "# ", TabSize: 2},
		Aliases:    []string{"yaml", "yml"},
		Extensions: []string{".yaml", ".yml"},
	},
	LangTOML: {
		ID:         LangTOML,
		Key:        "toml",
		Meta:       syntax.LanguageMetadata{Name: "TOML", Comment: "# ", TabSize: 2},
		Aliases:    []string{"toml"},
		Extensions: []string{".toml"},
		Filenames:  []string{"cargo.lock"},
	},
	LangSQL: {
		ID:         LangSQL,
		Key:        "sql",
		Meta:       syntax.LanguageMetadata{Name: "SQL", Comment: "-- ", TabSize: 2},
		Aliases:    []string{"sql", "postgres", "postgresql", "pgsql", "sqlite", "mysql"},
		Extensions: []string{".sql"},
	},
	LangBash: {
		ID:         LangBash,
		Key:        "bash",
		Meta:       syntax.LanguageMetadata{Name: "Shell", Comment: "# ", TabSize: 2},
		Aliases:    []string{"bash", "sh", "shell", "zsh", "console"},
		Extensions: []string{".sh", ".bash", ".zsh"},
		Filenames:  []string{".bashrc", ".bash_profile", ".zshrc", ".profile"},
		Shebangs:   []string{"sh", "bash", "zsh", "ash", "dash"},
	},
	LangCSS: {
		ID:         LangCSS,
		Key:        "css",
		Meta:       syntax.LanguageMetadata{Name: "CSS", TabSize: 2},
		Aliases:    []string{"css"},
		Extensions: []string{".css"},
	},
	LangHTML: {
		ID:         LangHTML,
		Key:        "html",
		Meta:       syntax.LanguageMetadata{Name: "HTML", TabSize: 2},
		Aliases:    []string{"html", "htm"},
		Extensions: []string{".html", ".htm"},
	},
	LangC: {
		ID:         LangC,
		Key:        "c",
		Meta:       syntax.LanguageMetadata{Name: "C", Comment: "// ", TabSize: 4},
		Aliases:    []string{"c"},
		Extensions: []string{".c", ".h"},
	},
	LangCPP: {
		ID:         LangCPP,
		Key:        "cpp",
		Meta:       syntax.LanguageMetadata{Name: "C++", Comment: "// ", TabSize: 4},
		Aliases:    []string{"cpp", "c++", "cxx", "cc", "hpp"},
		Extensions: []string{".cc", ".cpp", ".cxx", ".hpp", ".hh", ".hxx"},
	},
	LangMarkdown: {
		ID:         LangMarkdown,
		Key:        "markdown",
		Meta:       syntax.LanguageMetadata{Name: "Markdown", TabSize: 2},
		Aliases:    []string{"markdown", "md"},
		Extensions: []string{".md", ".markdown"},
	},
	LangMarkdownInline: {
		ID:           LangMarkdownInline,
		Key:          "markdown_inline",
		Meta:         syntax.LanguageMetadata{Name: "Markdown Inline", TabSize: 2},
		Aliases:      []string{"markdown_inline"},
		InternalOnly: true,
	},
	LangDiff: {
		ID:         LangDiff,
		Key:        "diff",
		Meta:       syntax.LanguageMetadata{Name: "Diff"},
		Aliases:    []string{"diff", "patch"},
		Extensions: []string{".diff", ".patch"},
	},
}

type lookupTables struct {
	byAlias map[string]LanguageID
	byExt   map[string]LanguageID
	byFile  map[string]LanguageID
	byBang  map[string]LanguageID
	names   []string
}

var tables = sync.OnceValue(func() *lookupTables {
	t := &lookupTables{
		byAlias: make(map[string]LanguageID, 64),
		byExt:   make(map[string]LanguageID, 48),
		byFile:  make(map[string]LanguageID, 16),
		byBang:  make(map[string]LanguageID, 16),
	}
	for _, info := range catalog {
		if !info.InternalOnly {
			t.names = append(t.names, info.Key)
		}
		for _, a := range info.Aliases {
			t.byAlias[strings.ToLower(a)] = info.ID
		}
		for _, ext := range info.Extensions {
			t.byExt[strings.ToLower(ext)] = info.ID
		}
		for _, f := range info.Filenames {
			t.byFile[strings.ToLower(f)] = info.ID
		}
		for _, sb := range info.Shebangs {
			t.byBang[strings.ToLower(sb)] = info.ID
		}
	}
	slices.Sort(t.names)
	return t
})

// Languages returns the sorted canonical keys of all user-selectable built-in
// languages.
func Languages() []string {
	return slices.Clone(tables().names)
}

// Resolve maps spec (explicit Language, Path filename/extension, or FirstLine
// shebang) to one of the built-in languages.
func Resolve(spec syntax.DocumentSpec) (LanguageInfo, bool) {
	t := tables()
	if lang := strings.ToLower(strings.TrimSpace(spec.Language)); lang != "" {
		if id, ok := t.byAlias[lang]; ok {
			return catalog[id], true
		}
	}
	if p := strings.TrimSpace(spec.Path); p != "" {
		p = strings.ReplaceAll(p, `\`, "/")
		base := strings.ToLower(path.Base(p))
		if id, ok := t.byFile[base]; ok {
			return catalog[id], true
		}
		if ext := path.Ext(base); ext != "" {
			if id, ok := t.byExt[ext]; ok {
				return catalog[id], true
			}
		}
	}
	if interp := parseShebang(spec.FirstLine); interp != "" {
		if id, ok := t.byBang[interp]; ok {
			return catalog[id], true
		}
	}
	return LanguageInfo{}, false
}

func parseShebang(firstLine string) string {
	line := strings.TrimSpace(firstLine)
	if !strings.HasPrefix(line, "#!") {
		return ""
	}
	fields := strings.Fields(strings.TrimSpace(line[2:]))
	if len(fields) == 0 {
		return ""
	}
	prog := strings.ToLower(path.Base(fields[0]))
	if prog == "env" {
		for _, f := range fields[1:] {
			if strings.HasPrefix(f, "-") || strings.Contains(f, "=") {
				continue
			}
			return strings.ToLower(path.Base(f))
		}
		return ""
	}
	return prog
}

func readQueryFile(langKey, name string) (string, bool) {
	raw, err := queryFS.ReadFile(path.Join("queries", langKey, name))
	if err != nil {
		return "", false
	}
	return string(raw), true
}

var defaultEngine = sync.OnceValue(func() *Engine {
	return NewEngine()
})

// Registry returns the shared process-wide built-in syntax.Registry, initialized
// lazily on first use. Calling Registry or importing this package does not
// mutate any global ggui defaults.
func Registry() syntax.Registry {
	return defaultEngine()
}
