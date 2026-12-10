package glob

import (
	"path"
	"strings"
)

// MatchAny reports whether relSlashPath matches any glob pattern (supporting ** segments).
func MatchAny(patterns []string, relSlashPath string) bool {
	target := trimCleanRelative(relSlashPath)
	if target == "" || target == "." {
		return false
	}
	for _, p := range patterns {
		if matchGlob(p, target) {
			return true
		}
	}
	return false
}

func trimCleanRelative(s string) string {
	for strings.HasPrefix(s, "./") {
		s = s[2:]
	}
	s = strings.Trim(s, "/")
	return s
}

func matchGlob(pattern, target string) bool {
	pattern = trimCleanRelative(pattern)
	if pattern == "" || pattern == "." {
		return false
	}
	return matchSegments(pattern, target)
}

func matchSegments(pat, target string) bool {
	for {
		pSeg, pRest, pOk := nextSegment(pat)
		if !pOk {
			_, _, tOk := nextSegment(target)
			return !tOk
		}
		if pSeg == "." {
			pat = pRest
			continue
		}
		if pSeg == "**" {
			// Collapse consecutive ** segments.
			for {
				nextP, nextRest, ok := nextSegment(pRest)
				if !ok || (nextP != "**" && nextP != ".") {
					break
				}
				pRest = nextRest
			}
			if _, _, hasMore := nextSegment(pRest); !hasMore {
				return true
			}
			cur := target
			for {
				if matchSegments(pRest, cur) {
					return true
				}
				_, nextT, tOk := nextSegment(cur)
				if !tOk {
					return false
				}
				cur = nextT
			}
		}

		tSeg, tRest, tOk := nextSegment(target)
		if !tOk {
			return false
		}
		if !matchSegment(pSeg, tSeg) {
			return false
		}
		pat = pRest
		target = tRest
	}
}

func nextSegment(s string) (seg, rest string, ok bool) {
	for len(s) > 0 && s[0] == '/' {
		s = s[1:]
	}
	if len(s) == 0 {
		return "", "", false
	}
	if idx := strings.IndexByte(s, '/'); idx >= 0 {
		return s[:idx], s[idx+1:], true
	}
	return s, "", true
}

func matchSegment(pat, seg string) bool {
	if !strings.ContainsAny(pat, "*?[\\") {
		return pat == seg
	}
	matched, err := path.Match(pat, seg)
	return err == nil && matched
}
