// Package templatesfs embeds the built-in YAML agent templates into the Silo binary.
package templatesfs

import "embed"

// BuiltinFS contains all built-in YAML agent templates.
//
//go:embed *.yaml
var BuiltinFS embed.FS
