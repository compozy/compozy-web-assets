// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "8c562fd2c168bf99b5584fdad012b21d132454d8a40df6c4870f933e9cab9cae"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "fc122bedd587ffa52859f99b7d0cccfa25a3cc51"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
