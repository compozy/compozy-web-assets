// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "39623d05ad6cdcaa814a6df59e20b11cbbe58341ad41777fc6aea4f080d42332"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "dc6878006a5482138fb8489c7ff0d5f35a9810ff"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
