package upload

import (
	"context"
	"errors"
	"fmt"

	"connectrpc.com/connect"

	"github.com/panyam/agni/datasheet/docparts"
	dsapi "github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi"
	"github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi/dsapiconnect"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// batchBytes bounds one UploadDatasheetBlobs request, as agni bounds an UploadBlobs.
const batchBytes = 64 << 20

// Remote is both sinks over a server's DatasheetStoreService, the sinks `agnids push` uses.
type Remote struct {
	Client dsapiconnect.DatasheetStoreServiceClient
}

var (
	_ PartsSink  = Remote{}
	_ RecordSink = Remote{}
)

// Missing implements PartsSink.
func (r Remote) Missing(ctx context.Context, parts []string, contentHash string) ([]string, bool, error) {
	resp, err := r.Client.FindMissingDatasheetBlobs(ctx, &dsapi.FindMissingDatasheetBlobsRequest{Parts: parts, ContentHash: contentHash})
	if err != nil {
		return nil, false, err
	}
	return resp.GetParts(), resp.GetPdf(), nil
}

// PutParts implements PartsSink, in requests of at most batchBytes.
func (r Remote) PutParts(ctx context.Context, parts []docparts.Part) error {
	var batch [][]byte
	size := 0
	flush := func() error {
		if len(batch) == 0 {
			return nil
		}
		_, err := r.Client.UploadDatasheetBlobs(ctx, &dsapi.UploadDatasheetBlobsRequest{Parts: batch})
		batch, size = nil, 0
		return err
	}
	for _, p := range parts {
		if size+len(p.Bytes) > batchBytes {
			if err := flush(); err != nil {
				return err
			}
		}
		batch, size = append(batch, p.Bytes), size+len(p.Bytes)
	}
	return flush()
}

// PutPDF implements PartsSink.
func (r Remote) PutPDF(ctx context.Context, contentHash string, pdf []byte) error {
	_, err := r.Client.UploadDatasheetBlobs(ctx, &dsapi.UploadDatasheetBlobsRequest{Pdf: pdf, ContentHash: contentHash})
	return err
}

// Create implements RecordSink.
func (r Remote) Create(ctx context.Context, rec *dsapi.Datasheet) (*dsapi.Datasheet, error) {
	return r.Client.CreateDatasheet(ctx, &dsapi.CreateDatasheetRequest{Datasheet: rec})
}

// Get implements RecordSink. A datasheet the server lacks wraps ErrNotFound.
func (r Remote) Get(ctx context.Context, name string) (*dsapi.Datasheet, error) {
	rec, err := r.Client.GetDatasheet(ctx, &dsapi.GetDatasheetRequest{Name: name})
	if connect.CodeOf(err) == connect.CodeNotFound {
		return nil, fmt.Errorf("%w: %s: %w", ErrNotFound, name, err)
	}
	return rec, err
}

// PutPages implements RecordSink. A server that still lacks a part names it, which means a part
// went missing between the upload and the page records, and the error says so.
func (r Remote) PutPages(ctx context.Context, parent, contentHash, producer string, pages []*dsapi.DocumentPage) (*dsapi.BatchCreateDatasheetPagesResponse, error) {
	out, err := r.Client.BatchCreateDatasheetPages(ctx, &dsapi.BatchCreateDatasheetPagesRequest{Parent: parent, ContentHash: contentHash, Producer: producer, Pages: pages})
	var ce *connect.Error
	if err != nil && errors.As(err, &ce) {
		for _, d := range ce.Details() {
			if v, derr := d.Value(); derr == nil {
				if bm, ok := v.(*webapi.BlobsMissing); ok {
					return nil, fmt.Errorf("the server lacks %d parts it was sent: %w", len(bm.GetSha256()), err)
				}
			}
		}
	}
	return out, err
}
