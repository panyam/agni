package main

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/panyam/agni/internal/records"
	"github.com/panyam/agni/service"
)

// backfillLeaseKey names the lease that lets one of the replicas sharing a store run the start's
// backfill. The holder renews it after each design it prepares, so backfillLeaseTTL bounds one
// design's preparing, not the whole pass.
const (
	backfillLeaseKey = "parts-backfill"
	backfillLeaseTTL = 15 * time.Minute
)

// backfillParts queues each stored design whose parts manifest is missing or stale for the
// preparer, when this server holds lease, and holds it until they are prepared (agni issue 2274). A
// replica that starts meanwhile skips the pass, and one that starts after finds every manifest
// current. It logs one line per design it queued, and one for an error, which leaves the server
// serving. done, when non-nil, hears the queued names once they are prepared, empty when none was
// queued, or nil when another server held the lease.
func backfillParts(ctx context.Context, prep *service.Preparer, names func(context.Context) ([]string, error), lease *records.Lease, log io.Writer, done func([]string)) {
	if done == nil {
		done = func([]string) {}
	}
	note := func(err error) { fmt.Fprintf(log, "note: preparing stored designs with no parts: %v\n", err) }
	if held, err := lease.Hold(ctx); err != nil || !held {
		if err != nil {
			note(err)
		}
		done(nil)
		return
	}
	defer func() { _ = lease.Release(context.WithoutCancel(ctx)) }()
	queued, err := prep.Backfill(ctx, names)
	for _, name := range queued {
		fmt.Fprintf(log, "preparing %s, whose parts this version has not made\n", name)
	}
	if err != nil {
		note(err)
	}
	for _, name := range queued {
		if prep.Wait(ctx, name) != nil {
			return
		}
		if _, err := lease.Hold(ctx); err != nil {
			note(err)
		}
	}
	if queued == nil {
		queued = []string{}
	}
	done(queued)
}
