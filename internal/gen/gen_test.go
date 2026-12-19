package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// TestGeneratedCodeIsUpToDate regenerates everything into a temporary
// directory and compares it with the committed files, which also shows that
// generation is reproducible.
func TestGeneratedCodeIsUpToDate(t *testing.T) {
	repo, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	tmp := t.TempDir()
	if err := os.Symlink(filepath.Join(repo, "spec"), filepath.Join(tmp, "spec")); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(tmp, "internal", "gen"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"internal/gen/llms_head.md", "internal/gen/live_fields.json", "README.md"} {
		b, err := os.ReadFile(filepath.Join(repo, f))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(tmp, f), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := run(tmp, false); err != nil {
		t.Fatal(err)
	}
	files := []string{"zz_platforms.go", "llms.txt", "README.md"}
	for _, p := range platforms {
		files = append(files, filepath.Join(p.Pkg, "zz_generated.go"))
	}
	for _, f := range files {
		want, err := os.ReadFile(filepath.Join(repo, f))
		if err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(filepath.Join(tmp, f))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s is out of date: run go generate ./...", f)
		}
	}
}

func TestNormalizeSplitsShorthandKeys(t *testing.T) {
	s := &Schema{Properties: &OMap[*Schema]{
		Keys: []string{"id / url", "(a, b)", "n / m"},
		M: map[string]*Schema{
			"id / url": {Type: []byte(`"string"`)},
			"(a, b)":   {Type: []byte(`"object"`)},
			"n / m":    {Type: []byte(`"object"`), Description: "d"},
		},
	}}
	var warned int
	normalize(s, "x", func(string) { warned++ })
	if got := s.Properties.Keys; len(got) != 4 || got[0] != "id" || got[1] != "url" || got[2] != "n" || got[3] != "m" {
		t.Fatalf("keys = %v", got)
	}
	if ts, _ := s.Properties.M["url"].Types(); len(ts) != 1 || ts[0] != "string" {
		t.Errorf("scalar type should be kept: %v", ts)
	}
	if ts, _ := s.Properties.M["n"].Types(); len(ts) != 0 {
		t.Errorf("object type of a shared row should be dropped: %v", ts)
	}
	if warned != 1 {
		t.Errorf("warnings = %d", warned)
	}
}

func TestInferAndMerge(t *testing.T) {
	cases := []struct {
		v    any
		want string
	}{
		{"x", "string"}, {1.0, "integer"}, {1.5, "number"}, {true, "boolean"}, {nil, ""},
		{[]any{"a", "b"}, "array:string"}, {[]any{1.0, 2.5}, "array:number"}, {[]any{"a", 1.0}, "array:any"},
		{map[string]any{}, "object"},
	}
	for _, c := range cases {
		if got := infer(c.v); got != c.want {
			t.Errorf("infer(%v) = %q, want %q", c.v, got, c.want)
		}
	}
	for _, c := range [][3]string{{"integer", "number", "number"}, {"", "string", "string"}, {"string", "integer", "any"}, {"array:any", "array:string", "array:string"}} {
		if got := mergeType(c[0], c[1]); got != c[2] {
			t.Errorf("mergeType(%q, %q) = %q, want %q", c[0], c[1], got, c[2])
		}
	}
}
