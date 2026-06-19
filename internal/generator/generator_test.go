package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/LeroyM084/pycreate/internal/project"
)

func TestGenerateBasic(t *testing.T) {
	assets := fstest.MapFS{
		"assets/templates/common/README.md.tmpl":         {Data: []byte("# {{.Project.Name}}\n")},
		"assets/templates/frameworks/flask/main.py.tmpl": {Data: []byte("# flask {{.Project.Name}}\n")},
	}
	dst := t.TempDir()
	p := project.Project{Name: "demo", Framework: "flask", Path: filepath.Join(dst, "demo")}

	g := Generator{Assets: assets}
	if err := g.Generate(p, []string{"flask"}); err != nil {
		t.Fatalf("Generate() error = %v", err)
	}

	mustExist := []string{
		filepath.Join(p.Path, "README.md"),
		filepath.Join(p.Path, "main.py"),
		filepath.Join(p.Path, "src"),
		filepath.Join(p.Path, "tests"),
	}
	for _, path := range mustExist {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("expected %s to exist: %v", path, err)
		}
	}

	readme, err := os.ReadFile(filepath.Join(p.Path, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(readme), "demo") {
		t.Errorf("README does not contain project name: %s", readme)
	}
}

func TestGenerateSkipsEmptyOutput(t *testing.T) {
	assets := fstest.MapFS{
		"assets/templates/common/conditional.txt.tmpl": {Data: []byte("{{if .Project.Quality}}content{{end}}")},
	}
	dst := t.TempDir()
	p := project.Project{Name: "demo", Path: filepath.Join(dst, "demo")}

	g := Generator{Assets: assets}
	if err := g.Generate(p, nil); err != nil {
		t.Fatalf("Generate() error = %v", err)
	}

	if _, err := os.Stat(filepath.Join(p.Path, "conditional.txt")); !os.IsNotExist(err) {
		t.Errorf("empty-rendered template should not produce a file (err=%v)", err)
	}
}

func TestGenerateRendersDockerOnly(t *testing.T) {
	assets := fstest.MapFS{
		"assets/templates/common/README.md.tmpl":        {Data: []byte("# {{.Project.Name}}\n")},
		"assets/templates/docker/Dockerfile.tmpl":       {Data: []byte("FROM python:3.12\n")},
		"assets/templates/docker/docker-compose.tmpl":   {Data: []byte("services: {}\n")},
		"assets/templates/frameworks/none/main.py.tmpl": {Data: []byte("print(1)\n")},
	}
	dst := t.TempDir()
	p := project.Project{Name: "demo", Framework: "none", Docker: false, Path: filepath.Join(dst, "demo")}

	g := Generator{Assets: assets}
	if err := g.Generate(p, nil); err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(p.Path, "Dockerfile")); !os.IsNotExist(err) {
		t.Errorf("Dockerfile should not be generated when Docker=false")
	}

	p2 := project.Project{Name: "demo2", Framework: "none", Docker: true, Path: filepath.Join(dst, "demo2")}
	if err := g.Generate(p2, nil); err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(p2.Path, "Dockerfile")); err != nil {
		t.Errorf("Dockerfile should be generated when Docker=true: %v", err)
	}
}

func TestGenerateUnknownFrameworkOK(t *testing.T) {
	assets := fstest.MapFS{
		"assets/templates/common/README.md.tmpl": {Data: []byte("# {{.Project.Name}}\n")},
	}
	dst := t.TempDir()
	p := project.Project{Name: "demo", Framework: "unknown-framework-xyz", Path: filepath.Join(dst, "demo")}

	g := Generator{Assets: assets}
	if err := g.Generate(p, nil); err != nil {
		t.Fatalf("Generate() should tolerate missing framework dir, got %v", err)
	}
}
