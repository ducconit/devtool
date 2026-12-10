package gomap

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ducconit/devtool/internal/config"
	"github.com/ducconit/devtool/internal/goload"
	"github.com/ducconit/devtool/internal/reporter"
)

func writeMapFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"go.mod": "module example.com/sampleapp\n\ngo 1.27.3\n",
		"internal/service/service.go": `package service

type Store interface {
	Get(id string) (string, error)
}

type Box[T any] struct {
	Value T
}

func NewName(prefix string) string {
	return prefix
}

func helperHidden() {}
`,
		"internal/repo/sql.go": `package repo

type SQLStore struct {
	DSN       string
	F1        int
	F2        int
	F3        int
	F4        int
	secretKey string
}

func (s *SQLStore) Get(id string) (string, error) {
	return id, nil
}
`,
		"cmd/app/main.go": `package main

import (
	"example.com/sampleapp/internal/repo"
	"example.com/sampleapp/internal/service"
)

func init() {}

func main() {
	var st service.Store = &repo.SQLStore{}
	_, _ = st.Get("1")
}
`,
		"gen/skip_gen.go": `package gen

type Generated struct {
	ID int
}
`,
	}

	for rel, content := range files {
		full := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestBuildMap_ContractsAndImplements(t *testing.T) {
	dir := writeMapFixture(t)
	target, err := goload.Load(context.Background(), dir, []string{"./..."}, false, goload.DefaultMode)
	if err != nil {
		t.Fatalf("goload.Load() error = %v", err)
	}

	global := config.DefaultGlobal()
	cfg := DefaultConfig()
	cfg.MaxFields = 2

	rep, err := Build(target, global, cfg)
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}
	if rep.Module != "example.com/sampleapp" {
		t.Fatalf("Module = %q, want example.com/sampleapp", rep.Module)
	}
	if len(rep.Packages) != 3 {
		t.Fatalf("got %d packages (gen/skip_gen.go must be excluded), want 3: %+v", len(rep.Packages), rep.Packages)
	}

	byPkg := make(map[string]PackageMap, len(rep.Packages))
	for _, p := range rep.Packages {
		byPkg[p.ImportPath] = p
	}

	appPkg, ok := byPkg["example.com/sampleapp/cmd/app"]
	if !ok {
		t.Fatalf("missing cmd/app package in %+v", rep.Packages)
	}
	if !appPkg.IsMain || len(appPkg.Entrypoints) != 2 {
		t.Fatalf("unexpected cmd/app entrypoints: %+v", appPkg)
	}
	if len(appPkg.InternalDeps) != 2 {
		t.Fatalf("expected 2 internal deps on cmd/app, got %v", appPkg.InternalDeps)
	}

	repoPkg := byPkg["example.com/sampleapp/internal/repo"]
	if len(repoPkg.Structs) != 1 {
		t.Fatalf("expected 1 struct in repo, got %+v", repoPkg.Structs)
	}
	sqlStore := repoPkg.Structs[0]
	if sqlStore.Name != "SQLStore" {
		t.Fatalf("struct name = %q, want SQLStore", sqlStore.Name)
	}
	if len(sqlStore.Fields) != 2 || sqlStore.OmittedFields != 3 {
		t.Fatalf("expected 2 displayed exported fields + 3 omitted, got fields=%v omitted=%d", sqlStore.Fields, sqlStore.OmittedFields)
	}
	if len(sqlStore.Implements) == 0 || !strings.Contains(strings.Join(sqlStore.Implements, ","), "service.Store") {
		t.Fatalf("expected SQLStore.Implements to include service.Store, got %v", sqlStore.Implements)
	}

	svcPkg := byPkg["example.com/sampleapp/internal/service"]
	if len(svcPkg.Funcs) != 1 || !strings.Contains(svcPkg.Funcs[0].Signature, "NewName") {
		t.Fatalf("expected only exported NewName func when Unexported=false, got %+v", svcPkg.Funcs)
	}

	cfgUnexp := DefaultConfig()
	cfgUnexp.Unexported = true
	repUnexp, err := Build(target, global, cfgUnexp)
	if err != nil {
		t.Fatalf("Build(Unexported=true) error = %v", err)
	}
	var foundHidden bool
	for _, p := range repUnexp.Packages {
		if p.ImportPath == "example.com/sampleapp/internal/service" {
			for _, fn := range p.Funcs {
				if strings.Contains(fn.Signature, "helperHidden") {
					foundHidden = true
				}
			}
		}
	}
	if !foundHidden {
		t.Error("expected helperHidden when Unexported=true")
	}
}

func TestWriteFormats(t *testing.T) {
	dir := writeMapFixture(t)
	target, err := goload.Load(context.Background(), dir, []string{"./..."}, false, goload.DefaultMode)
	if err != nil {
		t.Fatalf("goload.Load() error = %v", err)
	}
	rep, err := Build(target, config.DefaultGlobal(), DefaultConfig())
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}
	rep.Version = "0.1.0"

	var mdBuf bytes.Buffer
	if err := Write(&mdBuf, reporter.FormatText, rep); err != nil {
		t.Fatalf("Write(text) error = %v", err)
	}
	md := mdBuf.String()
	for _, want := range []string{
		"# Go Map: example.com/sampleapp",
		"## Package Graph",
		"### Interfaces",
		"### Structs",
		"implements:",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("markdown output missing %q:\n%s", want, md)
		}
	}

	var jsonBuf bytes.Buffer
	if err := Write(&jsonBuf, reporter.FormatJSON, rep); err != nil {
		t.Fatalf("Write(json) error = %v", err)
	}
	var decoded MapReport
	if err := json.Unmarshal(jsonBuf.Bytes(), &decoded); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, jsonBuf.String())
	}
	if decoded.Module != "example.com/sampleapp" || decoded.Stats.Packages != 3 {
		t.Fatalf("unexpected decoded MapReport: %+v", decoded)
	}
}
