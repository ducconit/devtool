package gocheck

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/ducconit/devtool/internal/diagnostic"
	"github.com/ducconit/devtool/internal/glob"
	"github.com/ducconit/devtool/internal/reporter"
)

func normalizeRelPath(workDir, p string) string {
	if p == "" {
		return ""
	}
	if !filepath.IsAbs(p) && workDir != "" {
		p = filepath.Join(workDir, p)
	}
	return reporter.RelativePath(workDir, p)
}

// ParseGofmtOutput parses line-separated file paths reported by `gofmt -l`.
func ParseGofmtOutput(workDir string, exclude []string, stdout string) []diagnostic.Finding {
	lines := strings.Split(stdout, "\n")
	findings := make([]diagnostic.Finding, 0, len(lines))
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		rel := normalizeRelPath(workDir, line)
		if glob.MatchAny(exclude, rel) {
			continue
		}
		findings = append(findings, diagnostic.Finding{
			Rule:       ToolGofmt,
			Severity:   diagnostic.SeverityWarn,
			File:       rel,
			Line:       1,
			Col:        1,
			Message:    "file is not formatted with gofmt",
			Suggestion: fmt.Sprintf("Run gofmt -w %s", rel),
		})
	}
	return findings
}

type goVetIssue struct {
	Posn           string `json:"posn"`
	Message        string `json:"message"`
	SuggestedFixes []struct {
		Message string `json:"message"`
	} `json:"suggested_fixes"`
}

// ParseGoVetJSON parses sequential JSON package objects emitted on stderr by `go vet -json`.
func ParseGoVetJSON(workDir string, exclude []string, stderr string) ([]diagnostic.Finding, error) {
	return parseVetStreamJSON(workDir, exclude, ToolGoVet, diagnostic.SeverityWarn, "", stderr)
}

// ParseGoFixJSON parses sequential JSON package objects emitted on stderr by `go vet -vettool=<fix> -json`.
func ParseGoFixJSON(workDir string, exclude []string, stderr string) ([]diagnostic.Finding, error) {
	return parseVetStreamJSON(workDir, exclude, ToolGofix, diagnostic.SeverityInfo, "Run go fix ./...", stderr)
}

func parseVetStreamJSON(
	workDir string,
	exclude []string,
	rulePrefix string,
	sev diagnostic.Severity,
	defaultSuggestion string,
	stderr string,
) ([]diagnostic.Finding, error) {
	trimmed := strings.TrimSpace(stderr)
	if trimmed == "" {
		return nil, nil
	}

	dec := jsontext.NewDecoder(strings.NewReader(trimmed))
	var findings []diagnostic.Finding
	for {
		var pkgMap map[string]map[string][]goVetIssue
		err := json.UnmarshalDecode(dec, &pkgMap)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("parse %s json: %w", rulePrefix, err)
		}
		for _, analyzers := range pkgMap {
			for analyzer, issues := range analyzers {
				for _, issue := range issues {
					file, line, col := parsePosn(workDir, issue.Posn)
					if file != "" && glob.MatchAny(exclude, file) {
						continue
					}
					suggestion := defaultSuggestion
					if len(issue.SuggestedFixes) > 0 && strings.TrimSpace(issue.SuggestedFixes[0].Message) != "" {
						suggestion = fmt.Sprintf("%s (or run go fix ./...)", strings.TrimSpace(issue.SuggestedFixes[0].Message))
					}
					findings = append(findings, diagnostic.Finding{
						Rule:       rulePrefix + "/" + analyzer,
						Severity:   sev,
						File:       file,
						Line:       line,
						Col:        col,
						Message:    strings.TrimSpace(issue.Message),
						Suggestion: suggestion,
					})
				}
			}
		}
	}
	return findings, nil
}

func parsePosn(workDir, posn string) (string, int, int) {
	posn = strings.TrimSpace(posn)
	if posn == "" {
		return "", 0, 0
	}
	parts := strings.Split(posn, ":")
	if len(parts) >= 3 {
		line, errL := strconv.Atoi(parts[len(parts)-2])
		col, errC := strconv.Atoi(parts[len(parts)-1])
		if errL == nil && errC == nil {
			file := strings.Join(parts[:len(parts)-2], ":")
			return normalizeRelPath(workDir, file), line, col
		}
	}
	if len(parts) >= 2 {
		line, errL := strconv.Atoi(parts[len(parts)-1])
		if errL == nil {
			file := strings.Join(parts[:len(parts)-1], ":")
			return normalizeRelPath(workDir, file), line, 1
		}
	}
	return normalizeRelPath(workDir, posn), 1, 1
}

type golangciReport struct {
	Issues []golangciIssue `json:"Issues"`
}

type golangciIssue struct {
	FromLinter string `json:"FromLinter"`
	Text       string `json:"Text"`
	Severity   string `json:"Severity"`
	Pos        struct {
		Filename string `json:"Filename"`
		Line     int    `json:"Line"`
		Column   int    `json:"Column"`
	} `json:"Pos"`
}

// ParseGolangciJSON parses golangci-lint v1/v2 JSON output into normalized findings.
func ParseGolangciJSON(workDir string, exclude []string, stdout string) ([]diagnostic.Finding, error) {
	trimmed := strings.TrimSpace(stdout)
	if trimmed == "" {
		return nil, nil
	}

	var rep golangciReport
	if err := json.Unmarshal([]byte(trimmed), &rep); err != nil {
		return nil, fmt.Errorf("parse golangci-lint json: %w", err)
	}

	findings := make([]diagnostic.Finding, 0, len(rep.Issues))
	for i := range rep.Issues {
		issue := &rep.Issues[i]
		rel := normalizeRelPath(workDir, issue.Pos.Filename)
		if rel != "" && glob.MatchAny(exclude, rel) {
			continue
		}
		line := issue.Pos.Line
		if line <= 0 {
			line = 1
		}
		col := issue.Pos.Column
		if col <= 0 {
			col = 1
		}
		findings = append(findings, diagnostic.Finding{
			Rule:     ToolGolangci + "/" + issue.FromLinter,
			Severity: mapGolangciSeverity(issue.Severity),
			File:     rel,
			Line:     line,
			Col:      col,
			Message:  strings.TrimSpace(issue.Text),
		})
	}
	return findings, nil
}

func mapGolangciSeverity(raw string) diagnostic.Severity {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "error", "err":
		return diagnostic.SeverityError
	case "info", "information":
		return diagnostic.SeverityInfo
	default:
		return diagnostic.SeverityWarn
	}
}

type govulnEvent struct {
	OSV     *govulnOSV     `json:"osv"`
	Finding *govulnFinding `json:"finding"`
}

type govulnOSV struct {
	ID      string   `json:"id"`
	Summary string   `json:"summary"`
	Aliases []string `json:"aliases"`
}

type govulnFinding struct {
	OSV          string        `json:"osv"`
	FixedVersion string        `json:"fixed_version"`
	Trace        []govulnFrame `json:"trace"`
}

type govulnFrame struct {
	Module   string `json:"module"`
	Package  string `json:"package"`
	Function string `json:"function"`
	Position *struct {
		Filename string `json:"filename"`
		Line     int    `json:"line"`
		Column   int    `json:"column"`
	} `json:"position"`
}

// ParseGovulncheckJSON parses streaming NDJSON events emitted by `govulncheck -json`.
func ParseGovulncheckJSON(workDir string, stdout string) ([]diagnostic.Finding, error) {
	trimmed := strings.TrimSpace(stdout)
	if trimmed == "" {
		return nil, nil
	}

	osvs := make(map[string]govulnOSV)
	var rawFindings []govulnFinding

	dec := jsontext.NewDecoder(strings.NewReader(trimmed))
	for {
		var ev govulnEvent
		err := json.UnmarshalDecode(dec, &ev)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("parse govulncheck json: %w", err)
		}
		if ev.OSV != nil && ev.OSV.ID != "" {
			osvs[ev.OSV.ID] = *ev.OSV
		}
		if ev.Finding != nil && ev.Finding.OSV != "" {
			rawFindings = append(rawFindings, *ev.Finding)
		}
	}

	findings := make([]diagnostic.Finding, 0, len(rawFindings))
	for _, rf := range rawFindings {
		sev := diagnostic.SeverityWarn
		file := "go.mod"
		line, col := 1, 1

		var foundPos bool
		for _, frame := range rf.Trace {
			if frame.Function != "" {
				sev = diagnostic.SeverityError
			}
			if !foundPos && frame.Position != nil && frame.Position.Filename != "" {
				file = normalizeRelPath(workDir, frame.Position.Filename)
				if frame.Position.Line > 0 {
					line = frame.Position.Line
				}
				if frame.Position.Column > 0 {
					col = frame.Position.Column
				}
				foundPos = true
			}
		}

		msg := rf.OSV
		if entry, ok := osvs[rf.OSV]; ok && entry.Summary != "" {
			msg = fmt.Sprintf("%s: %s", rf.OSV, entry.Summary)
		}

		var suggestion string
		if rf.FixedVersion != "" {
			suggestion = fmt.Sprintf("Upgrade vulnerable dependency to %s", rf.FixedVersion)
		}

		findings = append(findings, diagnostic.Finding{
			Rule:       ToolGovulncheck + "/" + rf.OSV,
			Severity:   sev,
			File:       file,
			Line:       line,
			Col:        col,
			Message:    msg,
			Suggestion: suggestion,
		})
	}
	return findings, nil
}
