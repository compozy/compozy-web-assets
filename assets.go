// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "04c202fc4e2f4908974b508f3088769ee97b7e33b894331d738af79e5d6576a7"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "df852c4a6a1648c37149bb865807b5aad5629c21"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
