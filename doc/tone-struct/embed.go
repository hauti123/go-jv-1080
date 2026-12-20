// Package tonestruct embeds the tone structure diagrams (structure-01..10.svg)
// and their stylesheet (grid.css) so the GUI can render them at runtime
// (see internal/gui/widget/pictogram.go).
package tonestruct

import "embed"

// FS holds structure-01..10.svg and grid.css.
//
//go:embed structure-*.svg grid.css
var FS embed.FS
