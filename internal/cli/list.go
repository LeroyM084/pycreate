package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"

	"github.com/spf13/cobra"

	pycreate "github.com/LeroyM084/pycreate"
	"github.com/LeroyM084/pycreate/internal/catalog"
)

func newListCmd() *cobra.Command {
	var asJSON bool

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List available frameworks and packs",
		RunE: func(cmd *cobra.Command, _ []string) error {
			cat, err := catalog.Load(pycreate.Assets)
			if err != nil {
				return fmt.Errorf("load catalog: %w", err)
			}
			if asJSON {
				return renderJSON(cmd.OutOrStdout(), cat)
			}
			return renderText(cmd.OutOrStdout(), cat)
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "machine-readable JSON output")
	return cmd
}

func renderText(w io.Writer, cat *catalog.Catalog) error {
	if _, err := fmt.Fprintln(w, "Frameworks:"); err != nil {
		return err
	}
	for _, name := range sortedKeys(cat.Frameworks) {
		f := cat.Frameworks[name]
		if _, err := fmt.Fprintf(w, "  - %s : %s\n", f.Name, f.Description); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintln(w, "\nPacks:"); err != nil {
		return err
	}
	for _, name := range sortedKeys(cat.Packs) {
		p := cat.Packs[name]
		if _, err := fmt.Fprintf(w, "  - %s : %s (%v)\n", p.Name, p.Description, p.Deps); err != nil {
			return err
		}
	}
	return nil
}

func renderJSON(w io.Writer, cat *catalog.Catalog) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(cat)
}

func sortedKeys[T any](m map[string]T) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
