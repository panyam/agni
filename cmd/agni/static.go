package main

import (
	"net"
	"net/http"

	"github.com/panyam/goapplib"
)

// staticHandler serves the viewer's static files from dir, which /static/ strips to (agni issue
// 2040). Say a browser reloads a board page on the browser engine. Before this it fetched the whole
// 54.9 MB agni.wasm again, since the file went out uncompressed and with no cache header.
//
// goapplib's PrecompressedFileServer sends the .br or .gz copy that tools/precompress wrote beside a
// file, brotli first, to a browser whose Accept-Encoding names it (agni issue 2163). It skips a copy
// older than its file, and gives every answer a strong ETag from the bytes sent. agni adds
// Cache-Control: no-cache, so a reload asks again and gets a 304 with no body. The asset URLs carry
// no build version, which is why the answer says no-cache rather than immutable.
//
// A browser on this machine gets the file as it is. Over a loopback socket 54.9 MB of agni.wasm
// arrives in about 30 ms, and decoding the brotli copy took about 100 ms, a cost Chrome pays again
// on every load since its cache keeps the encoded bytes. A request that names a proxy in
// X-Forwarded-For or Forwarded came from further away and gets the copy.
func staticHandler(dir string) http.Handler {
	files := goapplib.PrecompressedFileServer(http.Dir(dir), "br", "gzip")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		if onThisMachine(r) {
			r = r.Clone(r.Context())
			r.Header.Del("Accept-Encoding")
		}
		files.ServeHTTP(w, r)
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
