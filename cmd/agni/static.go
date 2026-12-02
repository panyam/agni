package main

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"mime"
	"net"
	"net/http"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// staticHandler serves the viewer's static files from dir, which /static/ strips to (agni issue
// 2040). Say a browser reloads a board page on the browser engine. Before this it fetched the whole
// 54.9 MB agni.wasm again, since the file went out uncompressed and with no cache header.
//
// A file with a .br or .gz copy beside it, written by tools/precompress, goes out as that copy to a
// browser whose Accept-Encoding names the encoding, brotli first. A copy older than its file is
// stale and never sent. Every answer carries Cache-Control: no-cache and a strong ETag from the
// bytes sent, so a reload asks again and gets a 304 with no body. The asset URLs carry no build
// version, which is why the answer says no-cache rather than immutable.
//
// A browser on this machine gets the file as it is. Over a loopback socket 54.9 MB of agni.wasm
// arrives in about 30 ms, and decoding the brotli copy took about 100 ms, a cost Chrome pays again
// on every load since its cache keeps the encoded bytes. A request that names a proxy in
// X-Forwarded-For or Forwarded came from further away and gets the copy.
//
// A directory or a missing file goes to http.FileServer, which answers as it did before.
func staticHandler(dir string) http.Handler {
	root := http.Dir(dir)
	files := http.FileServer(root)
	tags := &etagCache{byKey: map[string]string{}}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := path.Clean("/" + r.URL.Path)
		f, err := root.Open(name)
		if err != nil {
			files.ServeHTTP(w, r)
			return
		}
		st, err := f.Stat()
		if err != nil || st.IsDir() {
			f.Close()
			files.ServeHTTP(w, r)
			return
		}
		sent, sentStat, encoding := f, st, ""
		accepted := acceptedEncodings(r.Header.Get("Accept-Encoding"))
		if onThisMachine(r) {
			accepted = nil
		}
		for _, enc := range accepted {
			c, err := root.Open(name + enc.ext)
			if err != nil {
				continue
			}
			cs, err := c.Stat()
			if err != nil || cs.IsDir() || cs.ModTime().Before(st.ModTime()) {
				c.Close()
				continue
			}
			f.Close()
			sent, sentStat, encoding = c, cs, enc.name
			break
		}
		defer sent.Close()
		h := w.Header()
		h.Add("Vary", "Accept-Encoding")
		h.Set("Cache-Control", "no-cache")
		if t := mime.TypeByExtension(filepath.Ext(name)); t != "" {
			h.Set("Content-Type", t)
		}
		if encoding != "" {
			h.Set("Content-Encoding", encoding)
		}
		if tag, err := tags.of(name+encoding, sentStat.Size(), sentStat.ModTime(), sent); err == nil {
			h.Set("ETag", tag)
		}
		http.ServeContent(w, r, name, st.ModTime(), sent)
	})
}

// onThisMachine reports whether r came over a loopback socket with no proxy in front of it.
func onThisMachine(r *http.Request) bool {
	if r.Header.Get("X-Forwarded-For") != "" || r.Header.Get("Forwarded") != "" {
		return false
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

type staticEncoding struct{ name, ext string }

// acceptedEncodings lists the precompressed encodings a request's Accept-Encoding allows, brotli
// first since its copies are smaller. An encoding the header gives q=0 is refused.
func acceptedEncodings(header string) []staticEncoding {
	allowed := map[string]bool{}
	for _, part := range strings.Split(header, ",") {
		token, params, _ := strings.Cut(strings.TrimSpace(part), ";")
		q := strings.ReplaceAll(strings.TrimSpace(params), " ", "")
		allowed[strings.ToLower(strings.TrimSpace(token))] = q != "q=0" && q != "q=0.0" && q != "q=0.00" && q != "q=0.000"
	}
	var out []staticEncoding
	for _, e := range []staticEncoding{{"br", ".br"}, {"gzip", ".gz"}} {
		if allowed[e.name] {
			out = append(out, e)
		}
	}
	return out
}

// etagCache keeps each file's ETag by its name, size and modification time, so a 54.9 MB file is
// hashed once rather than on every request. The tag is a SHA-256 of the bytes sent, so two servers
// sending the same file agree on it whatever their files' times.
type etagCache struct {
	mu    sync.Mutex
	byKey map[string]string
}

func (c *etagCache) of(name string, size int64, mod time.Time, f io.ReadSeeker) (string, error) {
	key := name + "\x00" + mod.UTC().Format(time.RFC3339Nano) + "\x00" + strconv.FormatInt(size, 10)
	c.mu.Lock()
	tag, ok := c.byKey[key]
	c.mu.Unlock()
	if ok {
		return tag, nil
	}
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return "", err
	}
	tag = `"` + hex.EncodeToString(h.Sum(nil))[:32] + `"`
	c.mu.Lock()
	c.byKey[key] = tag
	c.mu.Unlock()
	return tag, nil
}
