package service

import "github.com/panyam/gocurrent"

// WithColdOpens has the cache read at most n designs at once on a miss, and returns c (agni issue
// 1827, `agni serve --cold-opens`). Reads of one design share its slot, keyed by the URI a cache
// key names, and a read made inside another read's build takes none (gocurrent.KeyGate, agni issue
// 2152). A read past the n-th waits for a slot, so a burst of first opens is read a few at a time
// rather than all at once in memory. n <= 0 reads any number at once.
func (c *DesignCache) WithColdOpens(n int) *DesignCache {
	if n <= 0 {
		c.cold = nil
		return c
	}
	c.cold = gocurrent.NewKeyGate[string](n)
	return c
}
