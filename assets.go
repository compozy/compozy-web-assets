// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "4d9282a9950a499c5f76bdb7d1796ece100421c80e9087518e5e9c17c9a963ee"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "1099f38bb16b6dff75d0aaa6d52e258a19fa2037"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
