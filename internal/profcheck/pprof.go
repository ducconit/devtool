package profcheck

import (
	"strconv"
	"strings"
)

// PprofEntry represents a single row parsed from `go tool pprof -top -lines`.
type PprofEntry struct {
	FlatStr    string
	FlatPctStr string
	CumStr     string
	CumPctStr  string
	FlatPct    float64
	CumPct     float64
	FuncName   string
	File       string
	Line       int
	Inline     bool
}

// ParsePprofTop parses text output produced by `go tool pprof -top -lines`.
func ParsePprofTop(output string) ([]PprofEntry, error) {
	entries := make([]PprofEntry, 0, 8)
	remaining := output
	for len(remaining) > 0 {
		var raw string
		if nl := strings.IndexByte(remaining, '\n'); nl >= 0 {
			raw = remaining[:nl]
			remaining = remaining[nl+1:]
		} else {
			raw = remaining
			remaining = ""
		}

		line := strings.TrimRight(raw, "\r")
		var entry PprofEntry
		if !parsePprofRow(line, &entry) {
			continue
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

func parsePprofRow(line string, out *PprofEntry) bool {
	flatStr, rest, ok := nextField(line)
	if !ok {
		return false
	}
	flatPctStr, rest, ok := nextField(rest)
	if !ok || !strings.HasSuffix(flatPctStr, "%") {
		return false
	}
	sumPctStr, rest, ok := nextField(rest)
	if !ok || !strings.HasSuffix(sumPctStr, "%") {
		return false
	}
	cumStr, rest, ok := nextField(rest)
	if !ok {
		return false
	}
	cumPctStr, rest, ok := nextField(rest)
	if !ok || !strings.HasSuffix(cumPctStr, "%") {
		return false
	}

	flatPct, ok1 := parsePercent(flatPctStr)
	cumPct, ok2 := parsePercent(cumPctStr)
	if !ok1 || !ok2 {
		return false
	}

	rest = strings.TrimSpace(rest)
	if rest == "" {
		return false
	}
	var inline bool
	if strings.HasSuffix(rest, " (inline)") {
		inline = true
		rest = strings.TrimSpace(strings.TrimSuffix(rest, " (inline)"))
	}

	funcName, file, lineNum := splitNodeLocation(rest)
	*out = PprofEntry{
		FlatStr:    flatStr,
		FlatPctStr: flatPctStr,
		CumStr:     cumStr,
		CumPctStr:  cumPctStr,
		FlatPct:    flatPct,
		CumPct:     cumPct,
		FuncName:   funcName,
		File:       file,
		Line:       lineNum,
		Inline:     inline,
	}
	return true
}

func nextField(s string) (field, rest string, ok bool) {
	i := 0
	for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
		i++
	}
	if i >= len(s) {
		return "", "", false
	}
	start := i
	for i < len(s) && s[i] != ' ' && s[i] != '\t' {
		i++
	}
	return s[start:i], s[i:], true
}

func parsePercent(raw string) (float64, bool) {
	trimmed := strings.TrimSuffix(strings.TrimSpace(raw), "%")
	val, err := strconv.ParseFloat(trimmed, 64)
	return val, err == nil
}

func splitNodeLocation(rest string) (funcName, file string, line int) {
	idx := strings.LastIndexAny(rest, " \t")
	if idx < 0 {
		return rest, "", 0
	}
	candidate := strings.TrimSpace(rest[idx+1:])
	colon := strings.LastIndex(candidate, ":")
	if colon > 0 {
		if n, err := strconv.Atoi(candidate[colon+1:]); err == nil && n > 0 {
			return strings.TrimSpace(rest[:idx]), candidate[:colon], n
		}
	}
	return rest, "", 0
}
