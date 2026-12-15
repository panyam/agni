package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/panyam/goapplib/storage/blobs"
	"google.golang.org/protobuf/encoding/protojson"

	"github.com/panyam/agni/datasheet/dsservice"
	dsapi "github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi"
	"github.com/panyam/agni/internal/storeurl"
	"github.com/panyam/agni/service"
)

// openDatasheetStore opens where pushed datasheets are kept (agni issue 2577): the parts store under
// answers, the store's datasheets and blobrefs kinds, and the uploads' blobs for the PDFs. It answers
// nil when answers or the store is empty, and the store's rpcs then say what to start agnids with.
// close removes what only this process can read.
func openDatasheetStore(ctx context.Context, st *storeurl.Store, answers string, auth bool, opts ...storeurl.Option) (*dsservice.DatasheetStore, func() error, error) {
	none := func() error { return nil }
	if answers == "" || st == nil {
		return nil, none, nil
	}
	parts, closeParts, err := storeurl.OpenParts(ctx, answers, opts...)
	if err != nil {
		return nil, none, err
	}
	uploads, err := st.UploadBlobs(ctx)
	if err != nil {
		_ = closeParts()
		return nil, none, err
	}
	var up blobs.Store
	if uploads != nil {
		up = uploads
	}
	refs := service.BlobRefsIn(storeurl.ServiceRecords{Store: st.Sub(service.BlobRefsKind)})
	s := dsservice.NewDatasheetStore(parts, up, storeurl.ServiceRecords{Store: st.Sub(dsservice.DatasheetsKind)}, refs)
	if auth {
		s.RequireCaller()
	}
	return s, closeParts, nil
}

// handlePushed serves a pushed datasheet's bytes: its parts by hash, a page's raw path as a redirect
// to its part, and its PDF. The gate in front of agnids decides who reads them, as it does every
// rpc, so a part needs no token of its own.
func handlePushed(mux *http.ServeMux, s *dsservice.DatasheetStore) {
	mux.Handle("GET "+dsservice.PartsPath+"{hash}", blobs.Handler(s.Parts(), blobs.HandlerOptions{
		Allow:     blobs.AllowAll,
		Type:      func(blobs.Hash) string { return "application/x-protobuf" },
		Encodings: []string{"br"},
	}))
	mux.HandleFunc("GET "+dsservice.PushedPath+"{datasheet}/pages/{page}/raw", func(w http.ResponseWriter, r *http.Request) {
		name := fmt.Sprintf("datasheets/%s/pages/%s", r.PathValue("datasheet"), r.PathValue("page"))
		p, err := s.GetDatasheetPage(r.Context(), &dsapi.GetDatasheetPageRequest{Name: name})
		if err != nil {
			http.Error(w, err.Error(), httpStatus(err))
			return
		}
		// The page's name stays while its bytes change, and the bytes may be cached for good.
		w.Header().Set("Cache-Control", "no-cache")
		http.Redirect(w, r, p.GetRawUri(), http.StatusFound)
	})
	// A datasheet's URL, as agnids datasheets create prints it, answers its record as protojson. The
	// workbench's page for it comes with agni issue 2578.
	mux.HandleFunc("GET /datasheets/{datasheet}", func(w http.ResponseWriter, r *http.Request) {
		rec, err := s.GetDatasheet(r.Context(), &dsapi.GetDatasheetRequest{Name: "datasheets/" + r.PathValue("datasheet")})
		if err != nil {
			http.Error(w, err.Error(), httpStatus(err))
			return
		}
		b, err := protojson.Marshal(rec)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-cache")
		_, _ = w.Write(b)
	})
	mux.HandleFunc("GET "+dsservice.PushedPath+"{datasheet}/pdf", func(w http.ResponseWriter, r *http.Request) {
		rc, err := s.PDF(r.Context(), r.PathValue("datasheet"))
		if err != nil {
			http.Error(w, err.Error(), httpStatus(err))
			return
		}
		defer rc.Close()
		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
		_, _ = io.Copy(w, rc)
	})
}

// httpStatus is an rpc error's status on a plain HTTP path.
func httpStatus(err error) int {
	switch {
	case errors.Is(err, service.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, service.ErrInvalidArgument):
		return http.StatusBadRequest
	case errors.Is(err, dsservice.ErrNoDatasheetStore):
		return http.StatusServiceUnavailable
	}
	return http.StatusInternalServerError
}
