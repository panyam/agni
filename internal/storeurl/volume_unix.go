//go:build unix

package storeurl

import "syscall"

// volumeFree is the bytes free to this process on the filesystem dir is on, and false when it can't
// be read.
func volumeFree(dir string) (int64, bool) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(dir, &st); err != nil {
		return 0, false
	}
	return int64(st.Bavail) * int64(st.Bsize), true // #nosec G115 -- a filesystem's block count and size fit an int64
}
