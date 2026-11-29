// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "ff9d078ea01d5843fc75304926c7e1a3501d74487b21a1d019bec8663ca1896a"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "c7bfc74d68bec203c619ebea3887ef4ab752cd51"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
