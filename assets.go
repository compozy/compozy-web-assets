// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "c6189704d79da7402c6d9c2e20ede5cecf001f4e677a07fde944d22fb9292b72"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "7b6457ca2fca2ff5cda36f02fc517bd90e87bada"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
