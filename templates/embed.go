package templates

import "embed"

// Files holds HTML templates embedded at build time.
//
//go:embed *.html
var Files embed.FS
