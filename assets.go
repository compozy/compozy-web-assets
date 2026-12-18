// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "5205f4cdc97722b0a34a058091bd4ff70bf547b014708fc847cbebb21ac93fbb"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "9e35214f9517afcfd9fbf74fc7d18bfa3f7aca8f"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
