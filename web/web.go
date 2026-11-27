// Package web містить вбудовану демонстраційну сторінку.
package web

import "embed"

//go:embed index.html
var Assets embed.FS
