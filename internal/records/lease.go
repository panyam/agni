package records

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
	"time"
)

// Lease lets one of the servers sharing a store run a job, such as polling linked sources, while
// the others skip it (agni issue 1827). The lease is one record naming its holder and the time it
// runs out. A holder renews it by holding it again before then. A server that stops holding it, by
// crashing or by losing the store, frees it once that time passes, and the next server to ask takes
// it.
type Lease struct {
	s      Store
	key    string
	holder string
	ttl    time.Duration
	now    func() time.Time
}

// lease is a Lease's record.
type lease struct {
	Holder string    `json:"holder"`
	Until  time.Time `json:"until"`
}

// NewLease returns the lease at key in s, held for ttl at a time by holder. Each process sharing s
// needs its own holder, and Holder gives one.
func NewLease(s Store, key, holder string, ttl time.Duration) *Lease {
	return &Lease{s: s, key: key, holder: holder, ttl: ttl, now: time.Now}
}

// Holder names this process for a Lease: the host name, which is the pod name on Kubernetes, and a
// random suffix, so two servers on one host hold apart.
func Holder() string {
	host, err := os.Hostname()
	if err != nil || host == "" {
		host = "agni"
	}
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return host + "-" + hex.EncodeToString(b)
}

// Hold reports whether this holder has the lease for the next ttl. It takes a lease that no one
// holds or whose time ran out, renews one it already holds, and leaves one another holder still
// holds. Two servers asking at once can't both get it, since the write goes through Update.
func (l *Lease) Hold(ctx context.Context) (bool, error) {
	var held bool
	err := Update(ctx, l.s, l.key, func(old []byte, exists bool) ([]byte, error) {
		held = false
		now := l.now()
		var cur lease
		if exists && json.Unmarshal(old, &cur) == nil && cur.Holder != l.holder && now.Before(cur.Until) {
			return nil, nil
		}
		held = true
		return json.Marshal(lease{Holder: l.holder, Until: now.Add(l.ttl)})
	})
	return held && err == nil, err
}

// Release frees the lease when this holder has it, so another server can take it at once rather
// than after its time runs out. A lease another holder has is left alone.
func (l *Lease) Release(ctx context.Context) error {
	return Update(ctx, l.s, l.key, func(old []byte, exists bool) ([]byte, error) {
		var cur lease
		if !exists || json.Unmarshal(old, &cur) != nil || cur.Holder != l.holder {
			return nil, nil
		}
		return json.Marshal(lease{Holder: l.holder})
	})
}
