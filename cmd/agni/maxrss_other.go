//go:build !unix

package main

// maxRSS is 0 where the OS offers no high-water mark without cgo, as on Windows.
func maxRSS() int64 { return 0 }
