package gomap

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"io"
	"strings"

	"github.com/ducconit/devtool/internal/reporter"
)

// Write renders report to w in Markdown (FormatText) or JSON (FormatJSON).
func Write(w io.Writer, format reporter.Format, report *MapReport) error {
	if report == nil {
		return fmt.Errorf("nil map report")
	}
	if report.Packages == nil {
		report.Packages = []PackageMap{}
	}
	switch format {
	case reporter.FormatJSON:
		if err := json.MarshalWrite(w, report, jsontext.WithIndent("  ")); err != nil {
			return fmt.Errorf("encode json map report: %w", err)
		}
		if _, err := io.WriteString(w, "\n"); err != nil {
			return fmt.Errorf("encode json map report newline: %w", err)
		}
		return nil
	case reporter.FormatText:
		return writeMarkdown(w, report)
	default:
		return fmt.Errorf("unsupported format %q", format)
	}
}

func writeMarkdown(w io.Writer, report *MapReport) error {
	var b strings.Builder
	fmt.Fprintf(&b, "# Go Map: %s\n\n", report.Module)
	fmt.Fprintf(&b, "Stats: packages=%d interfaces=%d structs=%d funcs=%d\n\n",
		report.Stats.Packages, report.Stats.Interfaces, report.Stats.Structs, report.Stats.Funcs)

	b.WriteString("## Package Graph\n\n")
	for i := range report.Packages {
		pkg := &report.Packages[i]
		if len(pkg.InternalDeps) == 0 {
			fmt.Fprintf(&b, "- `%s` (`%s`)\n", pkg.ImportPath, pkg.Dir)
		} else {
			fmt.Fprintf(&b, "- `%s` (`%s`) -> %s\n", pkg.ImportPath, pkg.Dir, strings.Join(pkg.InternalDeps, ", "))
		}
	}

	for i := range report.Packages {
		pkg := &report.Packages[i]
		fmt.Fprintf(&b, "\n## `%s`\n", pkg.ImportPath)
		if len(pkg.Entrypoints) > 0 {
			b.WriteString("\n### Entrypoints\n")
			for _, ep := range pkg.Entrypoints {
				fmt.Fprintf(&b, "- `%s` (%s:%d)\n", ep.Name, ep.File, ep.Line)
			}
		}
		if len(pkg.Interfaces) > 0 {
			b.WriteString("\n### Interfaces\n")
			for _, iface := range pkg.Interfaces {
				fmt.Fprintf(&b, "- `type %s interface` (%s:%d)\n", iface.Name, iface.File, iface.Line)
				for _, m := range iface.Methods {
					fmt.Fprintf(&b, "  - `%s`\n", m)
				}
			}
		}
		if len(pkg.Structs) > 0 {
			b.WriteString("\n### Structs\n")
			for j := range pkg.Structs {
				st := &pkg.Structs[j]
				fmt.Fprintf(&b, "- `type %s struct` (%s:%d)\n", st.Name, st.File, st.Line)
				if len(st.Implements) > 0 {
					fmt.Fprintf(&b, "  - implements: %s\n", strings.Join(st.Implements, ", "))
				}
				if len(st.Fields) > 0 {
					fieldSummary := strings.Join(st.Fields, "; ")
					if st.OmittedFields > 0 {
						fieldSummary = fmt.Sprintf("%s; +%d more", fieldSummary, st.OmittedFields)
					}
					fmt.Fprintf(&b, "  - fields: `%s`\n", fieldSummary)
				} else if st.OmittedFields > 0 {
					fmt.Fprintf(&b, "  - fields: +%d more\n", st.OmittedFields)
				}
				for _, m := range st.Methods {
					fmt.Fprintf(&b, "  - `%s`\n", m)
				}
			}
		}
		if len(pkg.Funcs) > 0 {
			b.WriteString("\n### Functions\n")
			for _, fn := range pkg.Funcs {
				fmt.Fprintf(&b, "- `%s` (%s:%d)\n", fn.Signature, fn.File, fn.Line)
			}
		}
	}

	_, err := io.WriteString(w, b.String())
	return err
}
