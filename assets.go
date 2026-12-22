// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "bf49149bef219a52a87b0f59a3a4e2428c42b32f8a0376a17a7d0173381b653b"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "8ba98d94ddd8a750efa1e016bc16da7c4e1d2b7f"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
