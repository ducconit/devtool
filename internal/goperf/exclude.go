package goperf

import "github.com/ducconit/devtool/internal/glob"

// MatchAnyGlob reports whether relSlashPath matches any glob pattern (supporting ** segments).
func MatchAnyGlob(patterns []string, relSlashPath string) bool {
	return glob.MatchAny(patterns, relSlashPath)
}
