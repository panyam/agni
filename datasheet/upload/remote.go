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

// PutRecord implements RecordSink. A server that still lacks a blob names it, which means a part
// went missing between the upload and the record, and the error says so.
func (r Remote) PutRecord(ctx context.Context, rec *dsapi.StoredDatasheet, catalog []byte, withPDF bool) (*dsapi.StoredDatasheet, error) {
	out, err := r.Client.UpdateDatasheet(ctx, &dsapi.UpdateDatasheetRequest{Datasheet: rec, Catalog: catalog, WithPdf: withPDF, AllowMissing: true})
	var ce *connect.Error
	if err != nil && errors.As(err, &ce) {
		for _, d := range ce.Details() {
			if v, derr := d.Value(); derr == nil {
				if bm, ok := v.(*webapi.BlobsMissing); ok {
					return nil, fmt.Errorf("the server lacks %d blobs it was sent: %w", len(bm.GetSha256()), err)
				}
			}
		}
	}
	return out, err
}
