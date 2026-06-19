// Package catalog loads the embedded definitions of frameworks and dependency
// packs shipped with pycreate.
package catalog

import (
	"fmt"
	"io/fs"
	"path"
	"strings"

	"gopkg.in/yaml.v3"
)

// Framework describes a Python framework option exposed to the user.
type Framework struct {
	Name        string   `yaml:"name" json:"name"`
	Description string   `yaml:"description" json:"description"`
	Deps        []string `yaml:"deps" json:"deps"`
	EntryPoint  string   `yaml:"entry_point" json:"entry_point,omitempty"`
}

// Pack groups a curated set of dependencies under a single name.
type Pack struct {
	Name        string   `yaml:"name" json:"name"`
	Description string   `yaml:"description" json:"description"`
	Deps        []string `yaml:"deps" json:"deps"`
}

// Catalog holds the loaded frameworks and packs, keyed by name.
type Catalog struct {
	Frameworks map[string]Framework `json:"frameworks"`
	Packs      map[string]Pack      `json:"packs"`
}

// Load reads every YAML file under assets/frameworks and assets/packs from
// the provided filesystem (typically the embedded one) and returns the
// resulting Catalog.
//
// Files that are not valid YAML produce a wrapped error pointing at the
// offending file name.
func Load(assets fs.FS) (*Catalog, error) {
	c := &Catalog{
		Frameworks: map[string]Framework{},
		Packs:      map[string]Pack{},
	}

	if err := loadDir(assets, "assets/frameworks", func(name string, data []byte) error {
		var f Framework
		if err := yaml.Unmarshal(data, &f); err != nil {
			return fmt.Errorf("framework %s: %w", name, err)
		}
		if f.Name == "" {
			f.Name = name
		}
		c.Frameworks[f.Name] = f
		return nil
	}); err != nil {
		return nil, err
	}

	if err := loadDir(assets, "assets/packs", func(name string, data []byte) error {
		var p Pack
		if err := yaml.Unmarshal(data, &p); err != nil {
			return fmt.Errorf("pack %s: %w", name, err)
		}
		if p.Name == "" {
			p.Name = name
		}
		c.Packs[p.Name] = p
		return nil
	}); err != nil {
		return nil, err
	}

	return c, nil
}

func loadDir(assets fs.FS, dir string, fn func(name string, data []byte) error) error {
	entries, err := fs.ReadDir(assets, dir)
	if err != nil {
		return fmt.Errorf("read %s: %w", dir, err)
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".yaml") {
			continue
		}
		full := path.Join(dir, e.Name())
		data, err := fs.ReadFile(assets, full)
		if err != nil {
			return fmt.Errorf("read %s: %w", full, err)
		}
		name := strings.TrimSuffix(e.Name(), ".yaml")
		if err := fn(name, data); err != nil {
			return err
		}
	}
	return nil
}

// PackDepsMap returns a map of pack name to dependency list, convenient for
// callers resolving the final dependency set.
func (c *Catalog) PackDepsMap() map[string][]string {
	out := map[string][]string{}
	for name, p := range c.Packs {
		out[name] = p.Deps
	}
	return out
}
