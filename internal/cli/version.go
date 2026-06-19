package cli

import (
	"fmt"
	"runtime"

	"github.com/spf13/cobra"
)

// Build-time variables injected by goreleaser through -ldflags:
//
//	-X github.com/LeroyM084/pycreate/internal/cli.version=...
//	-X github.com/LeroyM084/pycreate/internal/cli.commit=...
//	-X github.com/LeroyM084/pycreate/internal/cli.date=...
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print build version, commit and date",
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, err := fmt.Fprintf(cmd.OutOrStdout(),
				"pycreate %s (commit %s, built %s, %s/%s)\n",
				version, commit, date, runtime.GOOS, runtime.GOARCH,
			)
			return err
		},
	}
}
