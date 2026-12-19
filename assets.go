// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "2f2d55c88a295754cdda004c2f62841802d6aebe57c6e3f58fd1505d10564bf1"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "61824994e5ce89d5ff6ac25ea00a2eaff917eb7f"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
