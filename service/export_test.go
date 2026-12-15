package service

import (
	"context"
	"time"
)

// MarkFrozen records name as frozen with report and pins libraries, as FreezeDesign leaves a design,
// without running a ship report. A test of what a frozen design reads uses it.
func MarkFrozen(ctx context.Context, s *DesignService, name, report string, libraries []string) error {
	_, err := s.catalog.UpdateDesign(ctx, name, func(r *DesignRecord) {
		r.Ship = &ShipRecord{Report: report, Time: time.Now().UTC()}
		r.Libraries = libraries
	})
	return err
}
