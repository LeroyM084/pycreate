package catalog

import (
	"strings"
	"testing"
	"testing/fstest"
)

func TestLoad(t *testing.T) {
	assets := fstest.MapFS{
		"assets/frameworks/flask.yaml": {Data: []byte("name: flask\ndescription: Flask\ndeps: [flask]\n")},
		"assets/frameworks/none.yaml":  {Data: []byte("name: none\ndescription: Plain\n")},
		"assets/packs/data.yaml":       {Data: []byte("name: data\ndescription: Data\ndeps: [pandas, numpy]\n")},
		"assets/packs/ia.yaml":         {Data: []byte("description: AI\ndeps: [torch]\n")},
	}

	c, err := Load(assets)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if got := len(c.Frameworks); got != 2 {
		t.Fatalf("len(Frameworks) = %d, want 2", got)
	}
	if c.Frameworks["flask"].Description != "Flask" {
		t.Errorf("flask description = %q, want Flask", c.Frameworks["flask"].Description)
	}
	if got := len(c.Packs); got != 2 {
		t.Fatalf("len(Packs) = %d, want 2", got)
	}
	if c.Packs["ia"].Name != "ia" {
		t.Errorf("ia pack name fallback = %q, want ia (derived from filename)", c.Packs["ia"].Name)
	}
}

func TestLoadMalformedYAML(t *testing.T) {
	assets := fstest.MapFS{
		"assets/frameworks/broken.yaml": {Data: []byte(":\n  not yaml\nxxx ::: ")},
		"assets/packs/empty.yaml":       {Data: []byte("")},
	}
	_, err := Load(assets)
	if err == nil {
		t.Fatal("Load() error = nil, want error on malformed YAML")
	}
	if !strings.Contains(err.Error(), "broken") {
		t.Errorf("error = %v, want it to mention the offending file name", err)
	}
}

func TestLoadMissingDirectory(t *testing.T) {
	assets := fstest.MapFS{}
	_, err := Load(assets)
	if err == nil {
		t.Fatal("Load() with empty FS should fail (assets/frameworks missing)")
	}
}

func TestPackDepsMap(t *testing.T) {
	c := &Catalog{
		Packs: map[string]Pack{
			"data": {Name: "data", Deps: []string{"pandas"}},
			"ia":   {Name: "ia", Deps: []string{"torch"}},
		},
	}
	m := c.PackDepsMap()
	if len(m) != 2 {
		t.Fatalf("len = %d, want 2", len(m))
	}
	if m["data"][0] != "pandas" {
		t.Errorf("data deps = %v, want [pandas]", m["data"])
	}
}

func TestLoadIgnoresNonYAML(t *testing.T) {
	assets := fstest.MapFS{
		"assets/frameworks/flask.yaml": {Data: []byte("name: flask\n")},
		"assets/frameworks/readme.md":  {Data: []byte("ignored")},
		"assets/packs/data.yaml":       {Data: []byte("name: data\n")},
	}
	c, err := Load(assets)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(c.Frameworks) != 1 {
		t.Errorf("Frameworks count = %d, want 1 (non-yaml must be skipped)", len(c.Frameworks))
	}
}
