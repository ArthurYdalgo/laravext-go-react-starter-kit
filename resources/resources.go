package resources

import (
	"embed"
	"io/fs"

	"github.com/arthurydalgo/laravext-go"
)

//go:embed views
var views embed.FS

var Views, _ = fs.Sub(views, "views")

//go:embed all:js/nexus
var nexus embed.FS

// Nexus is the nexus directory, whose pages become the application's routes.
var Nexus, _ = fs.Sub(nexus, "js/nexus")

var Laravext = laravext.New(Nexus)
