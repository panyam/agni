package service

import (
	"context"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// ListDatasheetWork lists the parts the stored designs need datasheet facts for (agni issue 2578).
// It lists none until it reads the records the Preparer keeps.
func (s *DesignService) ListDatasheetWork(ctx context.Context, req *webapi.ListDatasheetWorkRequest) (*webapi.ListDatasheetWorkResponse, error) {
	return &webapi.ListDatasheetWorkResponse{}, nil
}
