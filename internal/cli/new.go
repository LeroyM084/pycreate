package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	pycreate "github.com/LeroyM084/pycreate"
	"github.com/LeroyM084/pycreate/internal/catalog"
	"github.com/LeroyM084/pycreate/internal/generator"
	"github.com/LeroyM084/pycreate/internal/project"
	"github.com/LeroyM084/pycreate/internal/prompt"
	"github.com/LeroyM084/pycreate/internal/runner"
)

// newOptions aggregates the CLI flag values for `pycreate new`.
type newOptions struct {
	name           string
	framework      string
	pythonVersion  string
	license        string
	packs          []string
	extraDeps      []string
	initGit        bool
	quality        bool
	docker         bool
	makefile       bool
	githubActions  bool
	vscode         bool
	dryRun         bool
	nonInteractive bool
}

func newNewCmd() *cobra.Command {
	var opts newOptions

	cmd := &cobra.Command{
		Use:   "new [name]",
		Short: "Create a new Python project",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				opts.name = args[0]
			}
			return runNew(cmd.Context(), cmd.OutOrStdout(), opts)
		},
	}

	cmd.Flags().StringVarP(&opts.framework, "framework", "f", "", "framework (flask, fastapi, django, streamlit, typer, click, litestar, none)")
	cmd.Flags().StringVar(&opts.pythonVersion, "python", "3.12", "minimum Python version (e.g. 3.10, 3.11, 3.12, 3.13)")
	cmd.Flags().StringVar(&opts.license, "license", "MIT", "license identifier (MIT, Apache-2.0, BSD-3-Clause, GPL-3.0, MPL-2.0, Proprietary)")
	cmd.Flags().StringSliceVarP(&opts.packs, "pack", "p", nil, "dependency packs (data, ia, web, testing, lint, db, cli, async, scraping, viz, dl, nlp, security, docs, cloud, notebook, api-client)")
	cmd.Flags().StringSliceVarP(&opts.extraDeps, "dep", "d", nil, "extra dependencies")
	cmd.Flags().BoolVar(&opts.initGit, "git", false, "init Git + initial commit")
	cmd.Flags().BoolVar(&opts.quality, "quality", false, "ruff + black + pre-commit")
	cmd.Flags().BoolVar(&opts.docker, "docker", false, "Dockerfile + docker-compose")
	cmd.Flags().BoolVar(&opts.makefile, "makefile", false, "Makefile with run/test/lint shortcuts")
	cmd.Flags().BoolVar(&opts.githubActions, "ci", false, "GitHub Actions workflow")
	cmd.Flags().BoolVar(&opts.vscode, "vscode", false, ".vscode/settings.json with Python defaults")
	cmd.Flags().BoolVar(&opts.dryRun, "dry-run", false, "do not execute uv/git")
	cmd.Flags().BoolVar(&opts.nonInteractive, "no-interactive", false, "skip prompts (flags required)")

	return cmd
}

// runNew is the testable entry point of the `new` command. It uses ctx for
// cancellation (Ctrl-C, timeouts) and writes user-facing output to out.
func runNew(ctx context.Context, out io.Writer, opts newOptions) error {
	cat, err := catalog.Load(pycreate.Assets)
	if err != nil {
		return fmt.Errorf("load catalog: %w", err)
	}

	p := project.Project{
		Name:          opts.name,
		Framework:     opts.framework,
		PythonVersion: opts.pythonVersion,
		License:       opts.license,
		Packs:         opts.packs,
		ExtraDeps:     opts.extraDeps,
		InitGit:       opts.initGit,
		Quality:       opts.quality,
		Docker:        opts.docker,
		Makefile:      opts.makefile,
		GithubActions: opts.githubActions,
		VSCode:        opts.vscode,
	}

	if !opts.nonInteractive {
		if !isTerminal(os.Stdin) {
			return errors.New("no interactive terminal detected: pass --no-interactive with required flags")
		}
		if err := prompt.Ask(cat, &p); err != nil {
			return fmt.Errorf("prompt: %w", err)
		}
	}

	if err := project.ValidateName(p.Name); err != nil {
		return fmt.Errorf("project name %q: %w", p.Name, err)
	}
	if _, ok := cat.Frameworks[p.Framework]; !ok {
		return fmt.Errorf("unknown framework: %q", p.Framework)
	}

	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("getwd: %w", err)
	}
	p.Path = filepath.Join(cwd, p.Name)
	if _, err := os.Stat(p.Path); err == nil {
		return fmt.Errorf("directory %s already exists", p.Path)
	}

	fw := cat.Frameworks[p.Framework]
	deps := p.AllDeps(fw.Deps, cat.PackDepsMap())

	fmt.Fprintf(out, "→ Generating %s (framework=%s)\n", p.Name, p.Framework)

	gen := generator.Generator{Assets: pycreate.Assets}
	if err := gen.Generate(p, deps); err != nil {
		cleanup(p.Path)
		return fmt.Errorf("generate: %w", err)
	}

	r := runner.Runner{Dir: p.Path, DryRun: opts.dryRun, Out: out}

	if len(deps) > 0 {
		fmt.Fprintf(out, "→ uv add %v\n", deps)
		uvArgs := append([]string{"add"}, deps...)
		if _, err := r.Run(ctx, "uv", uvArgs...); err != nil {
			cleanup(p.Path)
			return err
		}
	} else {
		fmt.Fprintln(out, "→ uv sync")
		if _, err := r.Run(ctx, "uv", "sync"); err != nil {
			cleanup(p.Path)
			return err
		}
	}

	if p.InitGit {
		fmt.Fprintln(out, "→ git init")
		if _, err := r.Run(ctx, "git", "init", "-q"); err != nil {
			return err
		}
		if _, err := r.Run(ctx, "git", "add", "."); err != nil {
			return err
		}
		if _, err := r.Run(ctx, "git", "commit", "-q", "-m", "chore: initial commit (pycreate)"); err != nil {
			return err
		}
		if p.Quality {
			fmt.Fprintln(out, "→ pre-commit install")
			if _, err := r.Run(ctx, "uv", "run", "pre-commit", "install"); err != nil {
				return err
			}
		}
	}

	fmt.Fprintf(out, "\nProject ready: %s\n", p.Path)
	return nil
}

// cleanup attempts to delete a partially generated project; errors are
// ignored on purpose because we are already on the failure path.
func cleanup(path string) {
	if path == "" {
		return
	}
	_ = os.RemoveAll(path)
}

// isTerminal reports whether f is connected to a character device.
func isTerminal(f *os.File) bool {
	st, err := f.Stat()
	if err != nil {
		return false
	}
	return (st.Mode() & os.ModeCharDevice) != 0
}
