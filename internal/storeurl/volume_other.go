//go:build !unix

package storeurl

// volumeFree reports nothing where syscall has no Statfs.
func volumeFree(string) (int64, bool) { return 0, false }
