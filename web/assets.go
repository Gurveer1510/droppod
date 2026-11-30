package web

import "embed"

// Assets contains the page and its browser modules.
//
//go:embed index.html app.js style.css
var Assets embed.FS
