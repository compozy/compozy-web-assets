// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "d476b873286f7ef3de60abee347f562a6b810899d04ea3f6dd3e7ac2a0e8190f"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "d6ec83c5255a2c87de00f97055e35327c7c8de3a"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
