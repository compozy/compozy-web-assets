// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "6166b9fa9903b123d0c5fcfda3f59a61266eafcc0ebd3f0f4cbd4e72c575a35c"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "c9118742c65a20b771b31d055c4171cdd2eb6c71"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
