// Package generator renders the embedded project templates onto disk.
package generator

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/LeroyM084/pycreate/internal/project"
)

// Generator renders templates from the embedded filesystem to the target
// project directory.
type Generator struct {
	Assets fs.FS
}

// TemplateData is the data passed to each Go text/template render. Fields are
// referenced directly from templates as `{{ .Project.Name }}`, etc.
type TemplateData struct {
	Project project.Project
	Deps    []string
}

// templateFuncs are helper functions exposed to every template.
var templateFuncs = template.FuncMap{
	// pyTag turns "3.12" into "312" for ruff/black target-version values.
	"pyTag": func(v string) string {
		out := ""
		for _, r := range v {
			if r >= '0' && r <= '9' {
				out += string(r)
			}
		}
		if out == "" {
			return "310"
		}
		return out
	},
}

// Generate produces the project skeleton on disk:
//   - the common template tree,
//   - the framework-specific template tree (if any),
//   - the docker template tree (when Project.Docker is true),
//   - the standard src/ and tests/ directories.
//
// File modes default to 0o644; directories to 0o755. The function does not
// roll back on partial failure — callers are expected to clean up.
func (g Generator) Generate(p project.Project, deps []string) error {
	if err := os.MkdirAll(p.Path, 0o755); err != nil {
		return fmt.Errorf("create root: %w", err)
	}

	data := TemplateData{Project: p, Deps: deps}

	if err := g.renderDir("assets/templates/common", p.Path, data); err != nil {
		return err
	}

	frameworkDir := filepath.Join("assets/templates/frameworks", p.Framework)
	if _, err := fs.Stat(g.Assets, frameworkDir); err == nil {
		if err := g.renderDir(frameworkDir, p.Path, data); err != nil {
			return err
		}
	}

	if p.Docker {
		dockerDir := "assets/templates/docker"
		if _, err := fs.Stat(g.Assets, dockerDir); err == nil {
			if err := g.renderDir(dockerDir, p.Path, data); err != nil {
				return err
			}
		}
	}

	if p.Makefile {
		if err := g.renderDirIfExists("assets/templates/optional/makefile", p.Path, data); err != nil {
			return err
		}
	}
	if p.GithubActions {
		if err := g.renderDirIfExists("assets/templates/optional/github", p.Path, data); err != nil {
			return err
		}
	}
	if p.VSCode {
		if err := g.renderDirIfExists("assets/templates/optional/vscode", p.Path, data); err != nil {
			return err
		}
	}
	if p.License != "" && p.License != "Proprietary" {
		licenseSrc := filepath.Join("assets/templates/licenses", p.License+".tmpl")
		if _, err := fs.Stat(g.Assets, licenseSrc); err == nil {
			if err := g.renderFile(licenseSrc, filepath.Join(p.Path, "LICENSE"), data); err != nil {
				return err
			}
		}
	}

	for _, sub := range []string{"src", "tests"} {
		if err := os.MkdirAll(filepath.Join(p.Path, sub), 0o755); err != nil {
			return fmt.Errorf("mkdir %s: %w", sub, err)
		}
	}

	return nil
}

// renderDirIfExists is a renderDir variant that silently skips when srcDir
// does not exist in the embedded FS — used for optional template trees.
func (g Generator) renderDirIfExists(srcDir, dstRoot string, data TemplateData) error {
	if _, err := fs.Stat(g.Assets, srcDir); err != nil {
		return nil
	}
	return g.renderDir(srcDir, dstRoot, data)
}

func (g Generator) renderDir(srcDir, dstRoot string, data TemplateData) error {
	return fs.WalkDir(g.Assets, srcDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(srcDir, p)
		if err != nil {
			return err
		}
		out := filepath.Join(dstRoot, strings.TrimSuffix(rel, ".tmpl"))
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			return err
		}
		return g.renderFile(p, out, data)
	})
}

func (g Generator) renderFile(src, dst string, data TemplateData) error {
	raw, err := fs.ReadFile(g.Assets, src)
	if err != nil {
		return fmt.Errorf("read %s: %w", src, err)
	}
	tmpl, err := template.New(filepath.Base(src)).Funcs(templateFuncs).Parse(string(raw))
	if err != nil {
		return fmt.Errorf("parse %s: %w", src, err)
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return fmt.Errorf("execute %s: %w", src, err)
	}
	if len(bytes.TrimSpace(buf.Bytes())) == 0 {
		return nil
	}
	if err := os.WriteFile(dst, buf.Bytes(), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", dst, err)
	}
	return nil
}
