package server

import (
	"net/http"

	"github.com/panyam/goapplib/storage/blobs"

	"github.com/panyam/agni/service"
)

// PartsPath is where a server serves a board's parts by hash (agni issue 2196).
const PartsPath = "/parts/"

// partsType is the Content-Type of every part. A part's PartRef names the message it decodes as.
const partsType = "application/x-protobuf"

// partsHandler serves GET and HEAD on /parts/{hash}?t={token}, the bytes of a part GetBoardParts
// listed, from the service's part store through goapplib's blobs.Handler (agni issue 2237). A part
// in a folder goes out as a file, so the server never holds it, and a browser that accepts brotli
// gets the copy the service wrote beside it. The token is the one GetBoardParts handed out for the
// hash, signed with key. A missing, expired or foreign token answers 403, and the client asks
// GetBoardParts again. A nil key refuses every fetch.
func partsHandler(svc *service.DesignViewService, key []byte) http.Handler {
	allow := func(*http.Request, blobs.Hash) error { return blobs.ErrInvalidToken }
	if len(key) > 0 {
		allow = blobs.AllowToken(key)
	}
	return blobs.Handler(svc.Parts(), blobs.HandlerOptions{
		Allow:     allow,
		Type:      func(blobs.Hash) string { return partsType },
		Encodings: []string{"br"},
	})
}
