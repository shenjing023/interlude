//go:build nsgo_bundled

package main

import "io/fs"

type emptyFS struct{}

func (emptyFS) Open(name string) (fs.File, error) {
	return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
}

// In nsgo_bundled builds (such as Android APKs), nsgo-tsx compiles and inlines
// the TSX bundle and assets ahead of time. Keep uiSource empty so raw source
// files and assets are not duplicated inside libnsgo.so.
var uiSource fs.FS = emptyFS{}
