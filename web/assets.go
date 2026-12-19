package web

import "embed"

// Assets contains the page and its browser modules.
//
//go:embed *.html *.js *.css *.webmanifest icons/*.png vendor/*.js vendor/noble/*.js vendor/noble/LICENSE.txt
var Assets embed.FS
