// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "39623d05ad6cdcaa814a6df59e20b11cbbe58341ad41777fc6aea4f080d42332"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "29768d4912707c197b98c1e696266325ddae3ad0"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
