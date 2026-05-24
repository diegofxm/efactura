package main

import "embed"

//go:embed web/templates/*.html
var TemplatesFS embed.FS
