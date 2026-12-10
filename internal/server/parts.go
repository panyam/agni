package server

import (
	"net/http"

	"connectrpc.com/connect"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"

	"github.com/panyam/goapplib/storage/blobs"

	"github.com/panyam/agni/service"
)

// PartsPath is where a server serves a board's parts by hash (agni issue 2196).
const PartsPath = "/parts/"

// partsType is the Content-Type of every part. A part's PartRef names the message it decodes as.
const partsType = "application/x-protobuf"

// partsHandler serves GET and HEAD on /parts/{hash}?t={token}, the bytes of a part GetParts
// listed, from the service's part store through goapplib's blobs.Handler (agni issue 2237). A part
// in a folder goes out as a file, so the server never holds it, and a browser that accepts brotli
// gets the copy the service wrote beside it. The token is the one GetParts handed out for the
// hash, signed with key. A missing, expired or foreign token answers 403, and the client asks
// GetParts again. A nil key refuses every fetch.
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

// RawPartPath is where a design's part redirects to its bytes, by the part's name (agni issue
// 2265). It is a Go ServeMux pattern, and the most specific one under /designs/, so the designs'
// pages keep every other path there.
const RawPartPath = "GET /designs/{design}/parts/{part}/raw"

// rawPartHandler answers /designs/{design}/parts/{part}/raw with a redirect to the part's raw_uri,
// the content-addressed /parts/{hash} with its token. The part's name stays while its bytes change,
// so the redirect says no-cache, and the bytes it leads to may be kept for good.
func rawPartHandler(svc *service.DesignService) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := "designs/" + r.PathValue("design") + "/parts/" + r.PathValue("part")
		p, err := svc.GetPart(r.Context(), &webapi.GetPartRequest{Name: name})
		if err != nil {
			http.Error(w, err.Error(), httpStatusOf(err))
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		http.Redirect(w, r, p.GetRawUri(), http.StatusFound)
	})
}

// httpStatusOf is the HTTP status of a service error, through the Connect code the rpcs answer it
// with.
func httpStatusOf(err error) int {
	switch connect.CodeOf(toConnectErr(err)) {
	case connect.CodeNotFound:
		return http.StatusNotFound
	case connect.CodeInvalidArgument:
		return http.StatusBadRequest
	case connect.CodePermissionDenied:
		return http.StatusForbidden
	case connect.CodeUnauthenticated:
		return http.StatusUnauthorized
	case connect.CodeFailedPrecondition:
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}
