// Package appicon provides the application's embedded PNG icon.
package appicon

import _ "embed"

// ID matches the Linux desktop entry and icon theme name.
const ID = "io.localsender.LocalSender"

// PNG is the 256px application icon. Treat the embedded bytes as read-only.
//
//go:embed icon-256.png
var PNG []byte
