// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "fc2445acfcb60f364c6ac8aa13fb56eeef17add1e501e5e07e79af0f7d2d2a03"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "b4045293a6354d0a1b7e1e5f19cccce6e5693707"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
