// Package template loads key=value template files and renders {{var}} placeholders.
package template

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

var placeholderRe = regexp.MustCompile(`\{\{([^{}]*)\}\}`)

// LoadTemplates reads a templates file where each non-empty line is "key=text".
// Lines without '=' are invalid; an empty file is invalid; a leading UTF-8 BOM is tolerated.
func LoadTemplates(path string) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read templates: %w", err)
	}
	content := strings.TrimPrefix(string(data), "\xef\xbb\xbf")
	if strings.TrimSpace(content) == "" {
		return nil, fmt.Errorf("templates file %q is empty", path)
	}
	out := make(map[string]string)
	for i, raw := range strings.Split(content, "\n") {
		line := strings.TrimRight(raw, "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		idx := strings.Index(line, "=")
		if idx <= 0 {
			return nil, fmt.Errorf("templates %q line %d: missing '=' separator: %q", path, i+1, line)
		}
		key := strings.TrimSpace(line[:idx])
		if key == "" {
			return nil, fmt.Errorf("templates %q line %d: empty key", path, i+1)
		}
		out[key] = line[idx+1:]
	}
	return out, nil
}

// Render replaces every {{name}} placeholder in tpl with the value from vars.
// If any referenced variable is missing, an error listing all missing names is returned.
// A template without placeholders is returned unchanged.
func Render(tpl string, vars map[string]string) (string, error) {
	var missing []string
	seen := map[string]bool{}
	result := placeholderRe.ReplaceAllStringFunc(tpl, func(m string) string {
		name := strings.TrimSpace(m[2 : len(m)-2])
		if v, ok := vars[name]; ok {
			return v
		}
		if !seen[name] {
			seen[name] = true
			missing = append(missing, name)
		}
		return m
	})
	if len(missing) > 0 {
		return "", fmt.Errorf("missing variables: %s", strings.Join(missing, ", "))
	}
	return result, nil
}
