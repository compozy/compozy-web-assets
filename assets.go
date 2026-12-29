// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "abf52543d4812c9da06491ff0651e5a3c0f6f78523c2cdb3526a5d8d7b8d3d8e"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "e00fecb19eb990c402c9d9f12d68fd9a10443bdf"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
