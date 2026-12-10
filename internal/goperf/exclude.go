package goperf

import (
	"path"
	"strings"
)

// MatchAnyGlob reports whether relSlashPath matches any glob pattern (supporting ** segments).
func MatchAnyGlob(patterns []string, relSlashPath string) bool {
	clean := path.Clean(strings.TrimPrefix(relSlashPath, "./"))
	for _, p := range patterns {
		if matchGlob(p, clean) {
			return true
		}
	}
	return false
}

func matchGlob(pattern, target string) bool {
	pattern = strings.TrimPrefix(path.Clean(pattern), "./")
	if pattern == "" || pattern == "." {
		return false
	}
	patSegs := strings.Split(pattern, "/")
	pathSegs := strings.Split(target, "/")
	return matchSegments(patSegs, pathSegs)
}

func matchSegments(pat, segs []string) bool {
	for len(pat) > 0 {
		if pat[0] == "**" {
			// Collapse consecutive ** segments.
			for len(pat) > 1 && pat[1] == "**" {
				pat = pat[1:]
			}
			if len(pat) == 1 {
				return true
			}
			for i := 0; i <= len(segs); i++ {
				if matchSegments(pat[1:], segs[i:]) {
					return true
				}
			}
			return false
		}
		if len(segs) == 0 {
			return false
		}
		matched, err := path.Match(pat[0], segs[0])
		if err != nil || !matched {
			return false
		}
		pat = pat[1:]
		segs = segs[1:]
	}
	return len(segs) == 0
}
