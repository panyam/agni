// precompress writes a brotli and a gzip copy beside each file it is given, as name.br and name.gz,
// for `agni serve` to send a browser that accepts either encoding (agni issue 2040). `make wasm`
// runs it on agni.wasm and `make ui` on the viewer's scripts and styles.
//
//	go run ./tools/precompress web/static/agni.wasm web/static/*.js
//
// Brotli runs at quality 9. On a 54.9 MB agni.wasm that took 3 s and wrote 9.5 MB, where quality 11
// took 68 s for 8.2 MB, too slow for every build. A copy newer than its file is left as it is, so a
// second run with nothing rebuilt writes nothing.
package main

import (
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/andybalholm/brotli"
)

const brotliQuality = 9

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: precompress FILE...")
		os.Exit(2)
	}
	for _, name := range os.Args[1:] {
		for _, enc := range encodings {
			if err := write(name, enc); err != nil {
				fmt.Fprintf(os.Stderr, "precompress: %s: %v\n", name, err)
				os.Exit(1)
			}
		}
	}
}

type encoding struct {
	ext    string
	writer func(io.Writer) io.WriteCloser
}

var encodings = []encoding{
	{".br", func(w io.Writer) io.WriteCloser { return brotli.NewWriterLevel(w, brotliQuality) }},
	{".gz", func(w io.Writer) io.WriteCloser {
		z, _ := gzip.NewWriterLevel(w, gzip.BestCompression) // #nosec G104 -- BestCompression is a valid level
		return z
	}},
}

// write compresses name into name+ext unless that copy is already newer than name. It writes to a
// temporary file and renames it, so a server never sends a half-written copy.
func write(name string, enc encoding) error {
	src, err := os.Stat(name) // #nosec G703 -- a build input the Makefile names
	if err != nil {
		return err
	}
	out := name + enc.ext
	if dst, err := os.Stat(out); err == nil && !dst.ModTime().Before(src.ModTime()) { // #nosec G703 -- the copy beside a build input the Makefile names
		return nil
	}
	in, err := os.Open(name) // #nosec G304 G703 -- a build input the Makefile names
	if err != nil {
		return err
	}
	defer in.Close()
	tmp, err := os.CreateTemp(filepath.Dir(name), filepath.Base(out)+".*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	z := enc.writer(tmp)
	if _, err := io.Copy(z, in); err != nil {
		tmp.Close()
		return err
	}
	if err := z.Close(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil { // #nosec G302 G703 -- a public static asset beside a build input
		return err
	}
	return os.Rename(tmp.Name(), out) // #nosec G703 -- the copy beside a build input the Makefile names
}
