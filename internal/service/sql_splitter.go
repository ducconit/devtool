package service

import (
	"strings"
	"unicode"
)

// splitSQLStatements splits a SQL script into individual statements while respecting
// single/double/backtick quotes, PostgreSQL dollar-quoted blocks ($tag$...$tag$),
// single-line comments (--), and block comments (/* ... */).
func splitSQLStatements(script string) []string {
	var stmts []string
	var cur strings.Builder

	n := len(script)
	i := 0

	var quoteChar byte
	var dollarTag string
	inLineComment := false
	inBlockComment := false

	for i < n {
		ch := script[i]

		if inLineComment {
			cur.WriteByte(ch)
			if ch == '\n' {
				inLineComment = false
			}
			i++
			continue
		}

		if inBlockComment {
			cur.WriteByte(ch)
			if ch == '*' && i+1 < n && script[i+1] == '/' {
				cur.WriteByte('/')
				i += 2
				inBlockComment = false
				continue
			}
			i++
			continue
		}

		if dollarTag != "" {
			if strings.HasPrefix(script[i:], dollarTag) {
				cur.WriteString(dollarTag)
				i += len(dollarTag)
				dollarTag = ""
				continue
			}
			cur.WriteByte(ch)
			i++
			continue
		}

		if quoteChar != 0 {
			cur.WriteByte(ch)
			if ch == '\\' && i+1 < n {
				cur.WriteByte(script[i+1])
				i += 2
				continue
			}
			if ch == quoteChar {
				if i+1 < n && script[i+1] == quoteChar {
					cur.WriteByte(script[i+1])
					i += 2
					continue
				}
				quoteChar = 0
			}
			i++
			continue
		}

		// Not in comment or quote
		if ch == '-' && i+1 < n && script[i+1] == '-' {
			inLineComment = true
			cur.WriteString("--")
			i += 2
			continue
		}
		if ch == '/' && i+1 < n && script[i+1] == '*' {
			inBlockComment = true
			cur.WriteString("/*")
			i += 2
			continue
		}
		if ch == '\'' || ch == '"' || ch == '`' {
			quoteChar = ch
			cur.WriteByte(ch)
			i++
			continue
		}
		if ch == '$' {
			if tag, ok := parseDollarTag(script[i:]); ok {
				dollarTag = tag
				cur.WriteString(tag)
				i += len(tag)
				continue
			}
		}

		if ch == ';' {
			if trimmed := strings.TrimSpace(cur.String()); trimmed != "" {
				stmts = append(stmts, trimmed)
			}
			cur.Reset()
			i++
			continue
		}

		cur.WriteByte(ch)
		i++
	}

	if trimmed := strings.TrimSpace(cur.String()); trimmed != "" {
		stmts = append(stmts, trimmed)
	}
	return stmts
}

func parseDollarTag(s string) (string, bool) {
	if len(s) < 2 || s[0] != '$' {
		return "", false
	}
	for j := 1; j < len(s); j++ {
		c := s[j]
		if c == '$' {
			return s[:j+1], true
		}
		if !(c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (j > 1 && c >= '0' && c <= '9')) {
			return "", false
		}
	}
	return "", false
}

func stripLeadingSQLComments(raw string) string {
	s := strings.TrimSpace(raw)
	for len(s) > 0 {
		switch {
		case strings.HasPrefix(s, "--"):
			idx := strings.IndexByte(s, '\n')
			if idx == -1 {
				return ""
			}
			s = strings.TrimSpace(s[idx+1:])
		case strings.HasPrefix(s, "/*"):
			end := strings.Index(s, "*/")
			if end == -1 {
				return ""
			}
			s = strings.TrimSpace(s[end+2:])
		default:
			return s
		}
	}
	return ""
}

func firstSQLKeyword(stmt string) string {
	cleaned := stripLeadingSQLComments(stmt)
	if cleaned == "" {
		return ""
	}
	var b strings.Builder
	for _, r := range cleaned {
		if unicode.IsLetter(r) || r == '_' {
			b.WriteRune(unicode.ToUpper(r))
		} else {
			break
		}
	}
	return b.String()
}

// isReadOnlySQL returns true only if every statement in script begins with a non-mutating keyword.
func isReadOnlySQL(script string) bool {
	stmts := splitSQLStatements(script)
	if len(stmts) == 0 {
		return false
	}
	for _, stmt := range stmts {
		kw := firstSQLKeyword(stmt)
		switch kw {
		case "SELECT", "SHOW", "DESCRIBE", "DESC", "EXPLAIN", "PRAGMA", "VALUES":
		case "WITH":
			// Ensure WITH CTE doesn't wrap INSERT/UPDATE/DELETE in read-only mode
			upper := strings.ToUpper(stripLeadingSQLComments(stmt))
			if strings.Contains(upper, " INSERT ") || strings.Contains(upper, " UPDATE ") || strings.Contains(upper, " DELETE ") {
				return false
			}
		default:
			return false
		}
	}
	return true
}
