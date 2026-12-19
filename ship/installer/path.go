package installer

import (
	"path"
	"strings"
)

// modifyPathList adds or removes dir in a semicolon-delimited Windows PATH
// string, preserving existing entries and avoiding duplicates.
func modifyPathList(current, dir string, add bool) (string, bool) {
	target := normalizePathEntry(dir)
	if target == "" {
		return current, false
	}
	var kept []string
	found := false
	for raw := range strings.SplitSeq(current, ";") {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		if strings.EqualFold(normalizePathEntry(trimmed), target) {
			found = true
			if !add {
				continue
			}
		}
		kept = append(kept, trimmed)
	}
	if add {
		if found {
			return current, false
		}
		kept = append(kept, strings.TrimSpace(dir))
		return strings.Join(kept, ";"), true
	}
	if !found {
		return current, false
	}
	return strings.Join(kept, ";"), true
}

func normalizePathEntry(p string) string {
	p = strings.TrimSpace(p)
	p = strings.TrimSpace(strings.Trim(p, `"`))
	if p == "" {
		return ""
	}
	p = strings.ReplaceAll(p, `\`, "/")
	// Handle Windows drive-letter paths (e.g. C:\, C:\Apps\..\Bin, C:foo)
	// consistently across all host OSes.
	if len(p) >= 2 && isASCIIAlpha(p[0]) && p[1] == ':' {
		drive := p[:2]
		rest := p[2:]
		if rest == "" {
			return drive
		}
		cleaned := path.Clean(rest)
		if strings.HasPrefix(rest, "/") {
			if cleaned == "/" {
				return drive + `\`
			}
			return drive + strings.ReplaceAll(cleaned, "/", `\`)
		}
		if cleaned == "." {
			return drive
		}
		return drive + strings.ReplaceAll(cleaned, "/", `\`)
	}
	// Preserve UNC prefix (\\server\share\...).
	if strings.HasPrefix(p, "//") {
		cleaned := path.Clean(p)
		return `\` + strings.ReplaceAll(cleaned, "/", `\`)
	}
	p = path.Clean(p)
	p = strings.ReplaceAll(p, "/", `\`)
	if len(p) > 3 {
		p = strings.TrimRight(p, `\/`)
	}
	return p
}

func isASCIIAlpha(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}
