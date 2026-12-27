// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "efb918eb338ee57e0fda2493284e2bb2f7a00ea1fbb07e2d34f143d2c5e5dfc0"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "82be27a80ba9041a947e41eaf2392cbc6f3df4bf"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
