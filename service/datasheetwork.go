package service

import (
	"context"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// ListDatasheetWork lists the parts the stored designs need datasheet facts for (agni issue 2578).
// It lists none until the server records each design's work list as it prepares it.
func (s *DesignService) ListDatasheetWork(ctx context.Context, req *webapi.ListDatasheetWorkRequest) (*webapi.ListDatasheetWorkResponse, error) {
	return &webapi.ListDatasheetWorkResponse{}, nil
}
