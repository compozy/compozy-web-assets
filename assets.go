// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "dc05446b889cbf507340fbcbd2676b939d24d38622fdcce88452b6d2c4248268"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "d2dc70eff9663460be4750c342dd8fb860f6d956"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
