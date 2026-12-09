package server

import (
	"io"
	"net/http"
	"strconv"
	"strings"

	"connectrpc.com/connect"

	"github.com/panyam/agni/service"
)

// PartsPath is where a server serves a board's parts by hash (agni issue 2196).
const PartsPath = "/parts/"

// partsHandler serves GET and HEAD on /parts/{hash}, the bytes of a part GetBoardParts listed. It
// streams the part from the store with a fixed buffer, so a part is never copied whole for the
// answer. The key names the bytes, so the answer is the key's ETag and immutable for a year, and
// private, as GetBoardLayers' is. The bytes go as stored, with no compression, until
// panyam/goapplib#297 serves a precompressed copy (agni issue 2237).
func partsHandler(svc *service.DesignViewService) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		key := strings.TrimPrefix(r.URL.Path, PartsPath)
		if !isPartKey(key) {
			http.Error(w, "a part hash is sha256: and 64 lowercase hex digits", http.StatusBadRequest)
			return
		}
		etag := `"` + key + `"`
		if r.Header.Get("If-None-Match") == etag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		rc, n, err := svc.OpenPart(r.Context(), key)
		if err != nil {
			ce := ConnectError(err)
			http.Error(w, ce.Message(), partStatus(ce.Code()))
			return
		}
		defer rc.Close()
		h := w.Header()
		h.Set("Content-Type", "application/octet-stream")
		h.Set("Content-Length", strconv.FormatInt(n, 10))
		h.Set("ETag", etag)
		h.Set("Cache-Control", "private, max-age=31536000, immutable")
		if r.Method == http.MethodHead {
			return
		}
		_, _ = io.Copy(w, rc)
	})
}

func isPartKey(h string) bool {
	k, ok := strings.CutPrefix(h, "sha256:")
	if !ok || len(k) != 64 {
		return false
	}
	for _, c := range k {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

// partStatus is the HTTP status for a refusal, by the code GetBoardParts would answer it with.
func partStatus(c connect.Code) int {
	switch c {
	case connect.CodeNotFound:
		return http.StatusNotFound
	case connect.CodeFailedPrecondition:
		return http.StatusPreconditionFailed
	case connect.CodePermissionDenied:
		return http.StatusForbidden
	case connect.CodeUnauthenticated:
		return http.StatusUnauthorized
	case connect.CodeInvalidArgument:
		return http.StatusBadRequest
	case connect.CodeResourceExhausted:
		return http.StatusTooManyRequests
	case connect.CodeUnavailable:
		return http.StatusServiceUnavailable
	}
	return http.StatusInternalServerError
}
