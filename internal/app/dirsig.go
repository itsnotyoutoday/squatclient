package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// dirSig is a cheap signature of a folder for the watchers: the name, size and modification time of every file in it and
// one level below (a theme can be "<id>/theme.json"). It only stats; nothing is read, so an idle client does no file I/O
// beyond listing the folders.
func dirSig(dir string) string {
	var b strings.Builder
	ents, err := os.ReadDir(dir)
	if err != nil {
		return "!" + err.Error()
	}
	for _, e := range ents {
		if e.IsDir() {
			sub, err := os.ReadDir(filepath.Join(dir, e.Name()))
			if err != nil {
				continue
			}
			for _, f := range sub {
				if fi, err := f.Info(); err == nil && !f.IsDir() {
					fmt.Fprintf(&b, "%s/%s:%d:%d|", e.Name(), f.Name(), fi.Size(), fi.ModTime().UnixNano())
				}
			}
			continue
		}
		if fi, err := e.Info(); err == nil {
			fmt.Fprintf(&b, "%s:%d:%d|", e.Name(), fi.Size(), fi.ModTime().UnixNano())
		}
	}
	return b.String()
}
