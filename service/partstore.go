package service

import "github.com/panyam/goapplib/storage/blobs"

// A PartStore keeps a board's parts by the SHA-256 of their bytes (agni issue 2196). It is goapplib's
// blobs.Store, so a host hands in a blobs.Dir for a folder, or a blobs.Cached for a bucket behind a
// local folder, and serves the parts from it with blobs.Handler. A part's hash is "sha256:" and 64
// lowercase hex digits, as PartRef.hash holds it.
//
// The service writes each part and a brotli copy of it, and reads a part back to answer
// GetBoardLayers, GetBoardKeys and GetBoardFeatures. It never sweeps the store: the host does, with
// the catalogs it still serves as the referrer.
type PartStore = blobs.Store
