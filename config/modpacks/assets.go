// Package modpacks provides the repository profiles compiled into mcservers.
package modpacks

import "embed"

//go:embed *.env
var Profiles embed.FS
