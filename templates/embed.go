package templates

import "embed"

// FS contains the embedded Inertia root templates.
//
//go:embed *.html
var FS embed.FS

// Root is the root template file used by the Inertia adapter.
const Root = "app.html"
