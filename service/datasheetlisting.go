package service

import (
	"context"
	"fmt"
	"path"

	"github.com/panyam/agni/core/param"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// DatasheetListingService serves the contract's DatasheetListingService over a param.Listing (agni
// issue 2516). `agnids params serve` and `agnids serve` both run it over the corpus's index.yaml.
type DatasheetListingService struct {
	listing param.Listing
}

// NewDatasheetListingService returns the service over listing, which must not be nil.
func NewDatasheetListingService(listing param.Listing) *DatasheetListingService {
	return &DatasheetListingService{listing: listing}
}

// ListDatasheets returns the rows that list the request's ordering code among their variants, or
// every row for an empty one. A listing that cannot be read is an error, never an empty answer.
func (s *DatasheetListingService) ListDatasheets(ctx context.Context, req *parampb.ListDatasheetsRequest) (*parampb.ListDatasheetsResponse, error) {
	rows, err := s.listing.Datasheets(ctx)
	if err != nil {
		return nil, err
	}
	if req.GetVariant() != "" {
		rows = param.ListedFor(rows, req.GetVariant())
	}
	return &parampb.ListDatasheetsResponse{Datasheets: rows}, nil
}

// GetDatasheet returns the row whose pdf is the request's, compared as cleaned paths. A path no row
// has is ErrNotFound.
func (s *DatasheetListingService) GetDatasheet(ctx context.Context, req *parampb.GetDatasheetRequest) (*parampb.Datasheet, error) {
	rows, err := s.listing.Datasheets(ctx)
	if err != nil {
		return nil, err
	}
	want := path.Clean(req.GetPdf())
	for _, d := range rows {
		if path.Clean(d.GetPdf()) == want {
			return d, nil
		}
	}
	return nil, fmt.Errorf("datasheet %q: %w", req.GetPdf(), ErrNotFound)
}
