// Package justray embeds the same installers used for a first installation.
package justray

import _ "embed"

//go:embed install.sh
var ShellInstaller string

//go:embed install.ps1
var PowerShellInstaller string
