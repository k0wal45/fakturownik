// Package web osadza zbudowany frontend (frontend/dist kopiowany do web/dist).
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var files embed.FS

// FS zwraca pliki frontendu z katalogu dist.
func FS() fs.FS {
	sub, err := fs.Sub(files, "dist")
	if err != nil {
		panic(err)
	}
	return sub
}
