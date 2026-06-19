// Package cli wires the Cobra command tree exposed by the pycreate binary.
package cli

import (
	"context"
	"io"
	"log/slog"
	"os"

	"github.com/spf13/cobra"
)

// loggerKey is the context key used to attach a *slog.Logger to a command's
// context. Tests can inject their own logger by setting it on cmd.Context.
type loggerKey struct{}

// Execute builds the root command and runs it with the provided context.
//
// The caller is expected to have configured the context to react to
// interrupt signals so that long-running subprocesses (uv, git) can be
// cancelled cleanly.
func Execute(ctx context.Context) error {
	root := newRootCmd(os.Stdout, os.Stderr)
	return root.ExecuteContext(ctx)
}

func newRootCmd(out, errOut io.Writer) *cobra.Command {
	var (
		verbose bool
		quiet   bool
	)

	root := &cobra.Command{
		Use:   "pycreate",
		Short: "Bootstrap ready-to-code Python projects",
		Long: `pycreate scaffolds Python projects ready to code.

Pick a framework (Flask, FastAPI, ...), select dependency packs
(data, ia, web, ...), install via uv and obtain a clean skeleton.`,
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			level := slog.LevelInfo
			switch {
			case quiet:
				level = slog.LevelError
			case verbose:
				level = slog.LevelDebug
			}
			handler := slog.NewTextHandler(errOut, &slog.HandlerOptions{Level: level})
			logger := slog.New(handler)
			cmd.SetContext(context.WithValue(cmd.Context(), loggerKey{}, logger))
			return nil
		},
	}
	root.SetOut(out)
	root.SetErr(errOut)

	root.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "verbose logging (debug)")
	root.PersistentFlags().BoolVarP(&quiet, "quiet", "q", false, "quiet mode (errors only)")

	root.AddCommand(newNewCmd())
	root.AddCommand(newListCmd())
	root.AddCommand(newVersionCmd())
	return root
}

// loggerFromContext extracts a logger attached by PersistentPreRunE; it falls
// back to a discard logger so package code never needs nil checks.
func loggerFromContext(ctx context.Context) *slog.Logger {
	if l, ok := ctx.Value(loggerKey{}).(*slog.Logger); ok && l != nil {
		return l
	}
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}
