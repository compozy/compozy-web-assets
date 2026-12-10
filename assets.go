// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "2a7b7c20e0a7b1271a702ef674c57776082c5d9028451d57b73b212949ca8ec2"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "09ab23030202fa1c42a2f2b40901531d4ac480b7"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
