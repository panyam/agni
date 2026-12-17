package service

import (
	"context"
	"time"
)

// MarkFrozen records name as frozen with report, as FreezeDesign leaves a design, without running a
// ship report. A test of what a frozen design reads uses it.
func MarkFrozen(ctx context.Context, s *DesignService, name, report string) error {
	_, err := s.catalog.UpdateDesign(ctx, name, func(r *DesignRecord) {
		r.Ship = &ShipRecord{Report: report, Time: time.Now().UTC()}
	})
	return err
}

// SetLegacyLibraries writes libraries into name's record as a record from before agni issue 2692
// held them, for a test of ConvertLibraries.
func SetLegacyLibraries(ctx context.Context, s *DesignService, name string, libraries []string) error {
	_, err := s.catalog.UpdateDesign(ctx, name, func(r *DesignRecord) { r.LegacyLibraries = libraries })
	return err
}
