package service

import (
	"context"
	"fmt"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// FreezeDesign marks a stored revision as shipped with a ship report (agni issue 2434). The next
// commits build it; until then it answers FAILED_PRECONDITION.
func (s *DesignService) FreezeDesign(ctx context.Context, req *webapi.FreezeDesignRequest) (*webapi.Design, error) {
	return nil, fmt.Errorf("%w: this server does not freeze designs yet", ErrFailedPrecondition)
}

// GetShipDelta says what changed for a frozen design since its ship report (agni issue 2434).
func (s *DesignService) GetShipDelta(ctx context.Context, req *webapi.GetShipDeltaRequest) (*webapi.ShipDelta, error) {
	return nil, fmt.Errorf("%w: this server does not freeze designs yet", ErrFailedPrecondition)
}
