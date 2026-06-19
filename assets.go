// Package pycreate embeds the assets shipped with the binary: framework and
// pack definitions, plus project templates.
package pycreate

import "embed"

// Assets is the embedded filesystem containing all YAML definitions and Go
// text/template files used by the generator.
//
//go:embed all:assets
var Assets embed.FS
