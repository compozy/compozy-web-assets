// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "7b114a2fef9f4541442ee4214e0825ab0d929a11514595faa9caff9779cfb291"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "da01820de06f2b33b9c1265b8891d6e5d221b302"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
