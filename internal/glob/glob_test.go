package glob

import "testing"

func TestMatchAny(t *testing.T) {
	excludes := []string{
		"**/vendor/**",
		"**/*_gen.go",
		"**/*.pb.go",
		"tmp/**",
	}

	tests := []struct {
		path string
		want bool
	}{
		{path: "vendor/pkg/a.go", want: true},
		{path: "sub/vendor/pkg/a.go", want: true},
		{path: "internal/api/model_gen.go", want: true},
		{path: "api/v1/service.pb.go", want: true},
		{path: "tmp/scratch.go", want: true},
		{path: "./tmp/nested/a.go", want: true},
		{path: "internal/goperf/rules.go", want: false},
		{path: "internal/vendor_helper/helper.go", want: false},
	}

	for _, tc := range tests {
		if got := MatchAny(excludes, tc.path); got != tc.want {
			t.Errorf("MatchAny(%q) = %v, want %v", tc.path, got, tc.want)
		}
	}
}

var benchSink bool

func BenchmarkMatchAny(b *testing.B) {
	excludes := []string{
		"**/vendor/**",
		"**/*_gen.go",
		"**/*.pb.go",
		"**/testdata/**",
	}
	paths := []string{
		"internal/goperf/rules.go",
		"sub/vendor/pkg/a.go",
		"api/v1/service.pb.go",
		"cmd/gocheck/main.go",
	}
	b.ReportAllocs()
	var i int
	for b.Loop() {
		benchSink = MatchAny(excludes, paths[i%len(paths)])
		i++
	}
}
