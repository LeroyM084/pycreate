package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/LeroyM084/pycreate/internal/catalog"
)

func sampleCatalog() *catalog.Catalog {
	return &catalog.Catalog{
		Frameworks: map[string]catalog.Framework{
			"flask":   {Name: "flask", Description: "Flask", Deps: []string{"flask"}},
			"fastapi": {Name: "fastapi", Description: "FastAPI", Deps: []string{"fastapi"}},
		},
		Packs: map[string]catalog.Pack{
			"data": {Name: "data", Description: "Data", Deps: []string{"pandas"}},
		},
	}
}

func TestRenderTextOrdered(t *testing.T) {
	var buf bytes.Buffer
	if err := renderText(&buf, sampleCatalog()); err != nil {
		t.Fatalf("renderText error = %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "Frameworks:") || !strings.Contains(out, "Packs:") {
		t.Errorf("missing headers in output: %s", out)
	}
	if idxFastapi := strings.Index(out, "fastapi"); idxFastapi == -1 || idxFastapi > strings.Index(out, "flask") {
		t.Errorf("output not sorted alphabetically: %s", out)
	}
}

func TestRenderJSONValid(t *testing.T) {
	var buf bytes.Buffer
	if err := renderJSON(&buf, sampleCatalog()); err != nil {
		t.Fatalf("renderJSON error = %v", err)
	}
	var decoded catalog.Catalog
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatalf("output is not valid JSON: %v", err)
	}
	if decoded.Frameworks["flask"].Name != "flask" {
		t.Errorf("round-trip lost framework data: %+v", decoded)
	}
}

func TestSortedKeys(t *testing.T) {
	m := map[string]int{"b": 1, "a": 2, "c": 3}
	got := sortedKeys(m)
	want := []string{"a", "b", "c"}
	for i, k := range want {
		if got[i] != k {
			t.Errorf("sortedKeys[%d] = %s, want %s", i, got[i], k)
		}
	}
}
