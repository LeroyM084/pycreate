// Package project models a Python project to be scaffolded.
package project

// Project describes the target scaffolded project: its identity, framework,
// dependency selection and feature toggles.
type Project struct {
	Name          string
	Path          string
	Framework     string
	PythonVersion string
	License       string
	Packs         []string
	ExtraDeps     []string
	InitGit       bool
	Quality       bool
	Docker        bool
	Makefile      bool
	GithubActions bool
	VSCode        bool
}

// AllDeps returns the deduplicated, ordered list of Python dependencies
// implied by the project: framework base, packs, extras, and optionally the
// quality toolchain (ruff, black, pre-commit).
//
// Order is deterministic for reproducible installations:
// framework first, then packs in declaration order, then extras, then quality.
func (p Project) AllDeps(framework []string, packs map[string][]string) []string {
	seen := map[string]struct{}{}
	out := []string{}
	add := func(deps []string) {
		for _, d := range deps {
			if _, ok := seen[d]; ok {
				continue
			}
			seen[d] = struct{}{}
			out = append(out, d)
		}
	}
	add(framework)
	for _, name := range p.Packs {
		add(packs[name])
	}
	add(p.ExtraDeps)
	if p.Quality {
		add([]string{"ruff", "black", "pre-commit"})
	}
	return out
}
