// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "f6d798bdbe02d6e937bae4d655a395444a8b9a21d0c5b31f472eacb27d34be52"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "a747c2cbcdd4181b6cb3b29fce105cfa19a0f2e3"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
