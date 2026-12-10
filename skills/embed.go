package skills

import (
	"embed"
	"fmt"
	"path"
	"strings"
)

//go:embed */SKILL.md
var embeddedSkills embed.FS

// Get returns the embedded SKILL.md content for the named tool.
func Get(tool string) (string, error) {
	if tool == "" || strings.ContainsAny(tool, "/\\.") {
		return "", fmt.Errorf("invalid tool name %q", tool)
	}
	data, err := embeddedSkills.ReadFile(path.Join(tool, "SKILL.md"))
	if err != nil {
		return "", fmt.Errorf("read embedded skill for %q: %w", tool, err)
	}
	return string(data), nil
}
