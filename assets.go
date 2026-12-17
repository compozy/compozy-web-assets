// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "0e820fbb17140a4b37a873b561a5bec645ddbedcb3c74d00ee304f71fbb0c5fd"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "4262df66521eaf7410b211b5cca1727d463effe4"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
