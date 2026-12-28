// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "687b5467cdd29a6e1f80d479e7b13c0cde5e3c27c95e22e71f3d91e51ab0e8ee"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "0e8deb6344f5eb1fd0208b3883b6c4182bb24631"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
