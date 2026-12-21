// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "cef597dabe9963d455fe63094faae46fd5ab0d10d9ff65758a319ce1ec5d5ce8"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "9f846411f9870f30a22c6b4f239c7bdca6399a2c"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
