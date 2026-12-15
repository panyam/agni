// Package fileurl writes and reads the file:// URL of a folder on this machine (agni issue 2585). On
// Windows the drive goes after the third slash, file:///C:/agni, since file://C:/agni names C: as a
// host, and every URL parser reads it that way.
package fileurl

import (
	"path/filepath"
	"runtime"
	"strings"
)

// Scheme starts every URL this package writes.
const Scheme = "file://"

// FromPath is the file:// URL of a path: file:///srv/agni, or file:///C:/agni on Windows. A relative
// path stays relative, as file://../params.
func FromPath(path string) string {
	return fromSlash(filepath.ToSlash(path))
}

func fromSlash(p string) string {
	if strings.HasPrefix(p, "/") {
		return Scheme + p
	}
	if len(p) >= 2 && isLetter(p[0]) && p[1] == ':' {
		return Scheme + "/" + p
	}
	return Scheme + p
}

// Path is the path on this machine that rest names, where rest is what follows file://. A relative
// rest, as in file://./params, stays relative. /srv/agni stays as it is, and /C:/agni on Windows is
// the folder C:\agni.
func Path(rest string) string {
	return filepath.FromSlash(pathFor(rest, runtime.GOOS))
}

func pathFor(rest, goos string) string {
	if goos == "windows" && len(rest) >= 3 && rest[0] == '/' && isLetter(rest[1]) && rest[2] == ':' {
		return rest[1:]
	}
	return rest
}

func isLetter(c byte) bool { return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' }
