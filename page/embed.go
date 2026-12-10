package page

import "embed"

//go:embed *.html background.jpg
var Files embed.FS

//go:embed style.css
var Style []byte
