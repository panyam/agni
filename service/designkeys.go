package service

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"strconv"
)

// RoutingHeader is the request header a client sends a design's routing key in (agni issue 1827). A
// router in front of several servers hashes it, so every request about one design reaches one server.
const RoutingHeader = "X-Agni-Design"

// DesignKeys numbers designs by their DesignIdentity, under a secret key (agni issues 1827, 2123). The
// number is the routing key a server issues on Design, Snapshot and the viewer page, and the design's
// number in `agni serve --diagnostics` lines. Servers given one key number a design alike, and nobody
// without the key can tell which design a number is.
type DesignKeys struct {
	key []byte
}

// NewDesignKeys numbers designs under key. An empty key draws a random one, whose numbers mean nothing
// past this process.
func NewDesignKeys(key []byte) *DesignKeys {
	if len(key) == 0 {
		key = make([]byte, 32)
		_, _ = rand.Read(key)
	}
	return &DesignKeys{key: key}
}

// Number is the number of the design whose DesignIdentity is id: a hash of id keyed by the key, cut to
// 48 bits so a JSON reader holds it exactly.
func (k *DesignKeys) Number(id string) uint64 {
	m := hmac.New(sha256.New, k.key)
	m.Write([]byte(id))
	var b [8]byte
	copy(b[2:], m.Sum(nil)[:6])
	return binary.BigEndian.Uint64(b[:])
}

// Derive returns a 32-byte key for another use of this key, named by label, such as the key that
// signs part tokens (agni issue 2247). Servers given one key derive one key per label, so a token one
// replica signs passes on another. A key drawn at random derives keys that mean nothing past this
// process. Different labels give unrelated keys, so no derived key reveals a design's number.
func (k *DesignKeys) Derive(label string) []byte {
	m := hmac.New(sha256.New, k.key)
	m.Write([]byte("agni derive\x00" + label))
	return m.Sum(nil)
}

// Key is the routing key of the design whose DesignIdentity is id, its Number in decimal. A nil
// DesignKeys or an empty uri gives "", which a client sends as no header.
func (k *DesignKeys) Key(id string) string {
	if k == nil || id == "" {
		return ""
	}
	return strconv.FormatUint(k.Number(id), 10)
}

// DesignIdentity is what DesignKeys numbers a design by: its resource name, "designs/{design}", when
// it has one, and otherwise the URI of the netlist it reads. A stored design's files move to a new
// folder on every write, so its name keeps its key across edits. A mounted design's folder, entry and
// companions all resolve to one netlist, so they share a key.
func DesignIdentity(name, netlist string) string {
	if name != "" {
		return name
	}
	return netlist
}

// routingKey is the routing key of the design whose DesignIdentity is id, or "" on a resolver that
// issues none.
func (r *ProjectResolver) routingKey(id string) string {
	if r == nil {
		return ""
	}
	return r.Routing.Key(id)
}
