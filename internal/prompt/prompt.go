// Package prompt collects user input through an interactive TUI form.
package prompt

import (
	"sort"

	"github.com/charmbracelet/huh"

	"github.com/LeroyM084/pycreate/internal/catalog"
	"github.com/LeroyM084/pycreate/internal/project"
)

// commonExtraDeps is a curated list of popular standalone packages users may
// want to add individually, on top of packs.
var commonExtraDeps = []struct{ Name, Description string }{
	{"requests", "HTTP client"},
	{"httpx", "Async-capable HTTP client"},
	{"pydantic", "Data validation"},
	{"python-dotenv", "Read .env files"},
	{"loguru", "Friendly logging"},
	{"rich", "Pretty terminal output"},
	{"tqdm", "Progress bars"},
	{"click", "CLI building blocks"},
	{"typer", "Typed CLIs"},
	{"pyyaml", "YAML parser"},
	{"orjson", "Fast JSON"},
	{"redis", "Redis client"},
	{"sqlalchemy", "SQL toolkit & ORM"},
	{"pytest", "Test runner"},
	{"pytest-asyncio", "Asyncio support for pytest"},
	{"mypy", "Static typing"},
	{"ruff", "Linter & formatter"},
	{"black", "Code formatter"},
	{"pre-commit", "Git hooks"},
	{"pandas", "DataFrames"},
	{"numpy", "Numerical arrays"},
	{"polars", "Fast DataFrames"},
	{"arrow", "Better datetimes"},
	{"pendulum", "Datetime made easier"},
	{"jinja2", "Templating"},
	{"pillow", "Image processing"},
	{"cryptography", "Crypto primitives"},
	{"pyjwt", "JWT tokens"},
	{"openai", "OpenAI SDK"},
	{"anthropic", "Anthropic SDK"},
}

// pythonVersions exposes the supported requires-python targets.
var pythonVersions = []string{"3.10", "3.11", "3.12", "3.13"}

// licenses lists the license identifiers the prompt offers.
var licenses = []struct{ Value, Label string }{
	{"MIT", "MIT — permissive, short"},
	{"Apache-2.0", "Apache 2.0 — permissive with patent grant"},
	{"BSD-3-Clause", "BSD 3-Clause — permissive"},
	{"GPL-3.0", "GPL 3.0 — copyleft"},
	{"MPL-2.0", "MPL 2.0 — weak copyleft"},
	{"Proprietary", "Proprietary — no LICENSE file"},
}

// Ask runs an interactive form that populates p with user choices, using c to
// drive framework and pack selection lists.
//
// Each prompt is rendered on its own page so the user focuses on one decision
// at a time. The form uses the Catppuccin theme for a friendlier look.
//
// The function returns nil on success, huh.ErrUserAborted when the user
// cancels (e.g. Ctrl-C), or project.ErrInvalidName when validation fails.
func Ask(c *catalog.Catalog, p *project.Project) error {
	frameworkOptions := make([]huh.Option[string], 0, len(c.Frameworks))
	for _, name := range sortedKeys(c.Frameworks) {
		f := c.Frameworks[name]
		label := f.Name
		if f.Description != "" {
			label = f.Name + "  ·  " + f.Description
		}
		frameworkOptions = append(frameworkOptions, huh.NewOption(label, f.Name))
	}

	packOptions := make([]huh.Option[string], 0, len(c.Packs))
	for _, name := range sortedKeys(c.Packs) {
		pk := c.Packs[name]
		label := pk.Name
		if pk.Description != "" {
			label = pk.Name + "  ·  " + pk.Description
		}
		packOptions = append(packOptions, huh.NewOption(label, pk.Name))
	}

	pyOptions := make([]huh.Option[string], 0, len(pythonVersions))
	for _, v := range pythonVersions {
		pyOptions = append(pyOptions, huh.NewOption("Python "+v, v))
	}

	licenseOptions := make([]huh.Option[string], 0, len(licenses))
	for _, l := range licenses {
		licenseOptions = append(licenseOptions, huh.NewOption(l.Label, l.Value))
	}

	extraDepOptions := make([]huh.Option[string], 0, len(commonExtraDeps))
	for _, d := range commonExtraDeps {
		extraDepOptions = append(extraDepOptions, huh.NewOption(d.Name+"  ·  "+d.Description, d.Name))
	}

	if p.PythonVersion == "" {
		p.PythonVersion = "3.12"
	}
	if p.License == "" {
		p.License = "MIT"
	}

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewNote().
				Title("✨  pycreate").
				Description("Let's bootstrap your Python project.\nPress enter to continue, ctrl+c to quit."),
		),
		huh.NewGroup(
			huh.NewInput().
				Title("Project name").
				Description("Lowercase letters, digits, dashes or underscores.").
				Placeholder("my-awesome-project").
				Prompt("➜ ").
				Value(&p.Name).
				Validate(project.ValidateName),
		),
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Python version").
				Description("Minimum Python required (requires-python in pyproject.toml).").
				Options(pyOptions...).
				Value(&p.PythonVersion),
		),
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Pick a framework").
				Description("The skeleton and base dependencies depend on this.").
				Options(frameworkOptions...).
				Value(&p.Framework),
		),
		huh.NewGroup(
			huh.NewMultiSelect[string]().
				Title("Dependency packs").
				Description("Curated bundles. Space to toggle, enter to confirm.").
				Options(packOptions...).
				Value(&p.Packs),
		),
		huh.NewGroup(
			huh.NewMultiSelect[string]().
				Title("Extra packages").
				Description("Cherry-pick individual dependencies on top of the packs.").
				Options(extraDepOptions...).
				Value(&p.ExtraDeps),
		),
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("License").
				Description("Generates a LICENSE file (except Proprietary).").
				Options(licenseOptions...).
				Value(&p.License),
		),
		huh.NewGroup(
			huh.NewConfirm().
				Title("Initialize Git?").
				Description("Runs 'git init' and creates an initial commit.").
				Affirmative("Yes ✓").
				Negative("Skip").
				Value(&p.InitGit),
		),
		huh.NewGroup(
			huh.NewConfirm().
				Title("Quality tooling?").
				Description("Adds ruff, black and pre-commit hooks to keep the codebase clean.").
				Affirmative("Yes ✓").
				Negative("Skip").
				Value(&p.Quality),
		),
		huh.NewGroup(
			huh.NewConfirm().
				Title("Docker support?").
				Description("Generates a Dockerfile and docker-compose.yml tailored to the framework.").
				Affirmative("Yes ✓").
				Negative("Skip").
				Value(&p.Docker),
		),
		huh.NewGroup(
			huh.NewConfirm().
				Title("Makefile?").
				Description("Adds a Makefile with common shortcuts (run, test, lint, fmt).").
				Affirmative("Yes ✓").
				Negative("Skip").
				Value(&p.Makefile),
		),
		huh.NewGroup(
			huh.NewConfirm().
				Title("GitHub Actions?").
				Description("Adds a CI workflow running tests and lint on push/PR.").
				Affirmative("Yes ✓").
				Negative("Skip").
				Value(&p.GithubActions),
		),
		huh.NewGroup(
			huh.NewConfirm().
				Title("VSCode settings?").
				Description("Adds .vscode/settings.json with sane Python defaults.").
				Affirmative("Yes ✓").
				Negative("Skip").
				Value(&p.VSCode),
		),
	).WithTheme(huh.ThemeCatppuccin()).
		WithShowHelp(true).
		WithShowErrors(true)

	return form.Run()
}

func sortedKeys[T any](m map[string]T) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
