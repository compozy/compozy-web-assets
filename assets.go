// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "6f62fac4ba7f228bd51f3ca3828646ba26e0a3833e8212a4b7978761d5d3b6f1"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "df8e91bf44b3529ed363d229c9d1d3f5c184850e"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
