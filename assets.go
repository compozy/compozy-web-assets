// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "42f0ca5571c46cf297c904e0458c7ecd86368d6b9d33857f30de004f0e006f0a"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "893010b071bd70e3dbe34cf14b74a85c92f65b66"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
