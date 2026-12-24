// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "5a0c1d69a9b53d1975a7a418dc196324985e70f170ef53a8bba482b3ef4ff8e6"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "bbd3de1bfb4a13e3aef302505f50af41cd4c78c8"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
