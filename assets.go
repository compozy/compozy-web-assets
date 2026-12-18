// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "10c5425d681684de555ccb78c595abe18cebc10b03bfcb0653c2265e924569cf"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "4481d0bd218f4b11e79d30578f2c1543df8c8f00"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
