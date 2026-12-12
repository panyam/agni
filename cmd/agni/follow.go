package main

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/mountset"
	"github.com/panyam/goapplib/storage/drivers/azblob"
	"github.com/panyam/goapplib/storage/drivers/msgraph"

	"github.com/panyam/goapplib/storage/mounts"
	"github.com/panyam/goapplib/storage/mounts/github"
	"github.com/panyam/oneauth/outbound"

	"github.com/panyam/agni/internal/records"
	"github.com/panyam/agni/service"
)

// githubHookPath is where GitHub sends a repo's push webhook (agni issue 1726). The auth gate lets
// it through without a token, since the delivery's signature proves it came from GitHub.
const githubHookPath = "/hooks/github"

// follower moves the designs that follow a branch or a folder when the source moves, from a push
// webhook or a poll (agni issue 1726). It runs one move at a time, so a push and a poll never sync
// one design at once.
type follower struct {
	designs *service.DesignService
	// packs, when set, moves the linked packs a push or a poll names too (agni issue 1801).
	packs *service.PackService
	// life ends with the server. A move runs on it rather than on the request, since GitHub hangs up
	// after ten seconds and a sync of a large board takes longer.
	life context.Context
	log  io.Writer
	mu   sync.Mutex
	// wg counts the moves and the poll loop still running. The server waits on it after life ends,
	// so it never exits with a sync half-written to its store (agni issue 1867).
	wg sync.WaitGroup
	// lease, when set, lets one of the servers sharing the store poll, and the others skip their
	// passes (agni issue 1827). Without it every pass runs.
	lease *records.Lease
	// polled counts the passes this server ran.
	polled atomic.Int32
	// turns, when set, hears each pass this server runs: the time before it asked for the lease
	// and the time after it got it. The lease took its turn between the two. A test checks two
	// replicas' turns against the lease term (agni issue 2339).
	turns func(asked, held time.Time)
	// leading says whether the last pass held the lease, so the log names each change once.
	leading bool
	// ingest names the mounts whose folders become stored designs as they arrive (--ingest-mount,
	// agni issue 2268). A poll pass ingests each, and so does a change in one's source.
	ingest []string
	// mountsOf names the mounts over a source, so a change ingests the --ingest-mount it reaches.
	mountsOf func(ctx context.Context, source string) ([]string, error)
	// ingested counts the ingest passes this server ran, for a test to wait on.
	ingested atomic.Int32
}

// ingestAtStart ingests each --ingest-mount once as the server starts, so a board dropped while it
// was down is ingested with no event. Behind the poll lease only the replica holding it does.
func ingestAtStart(f *follower) {
	if len(f.ingest) == 0 {
		return
	}
	if f.lease != nil {
		if held, err := f.lease.Hold(f.life); err != nil || !held {
			return
		}
	}
	f.ingestAll("start")
}

// ingestAll makes each --ingest-mount's new or changed folders into stored designs, now, after any
// move still running (agni issue 2268). It logs one line per design it added or updated or refused.
func (f *follower) ingestAll(what string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.ingestLocked(what, f.ingest)
}

// ingestLocked ingests mounts while the caller holds f.mu.
func (f *follower) ingestLocked(what string, mounts []string) {
	for _, m := range mounts {
		if f.life.Err() != nil {
			return
		}
		results, err := f.designs.IngestMount(f.life, m)
		for _, r := range results {
			switch r.GetOutcome() {
			case webapi.AddOutcome_ADD_OUTCOME_ADDED:
				fmt.Fprintf(f.log, "%s: ingested %s from %s in %s\n", what, r.GetDesign(), folderName(r.GetFolder()), m)
			case webapi.AddOutcome_ADD_OUTCOME_UPDATED:
				fmt.Fprintf(f.log, "%s: updated %s from %s in %s\n", what, r.GetDesign(), folderName(r.GetFolder()), m)
			case webapi.AddOutcome_ADD_OUTCOME_REFUSED:
				fmt.Fprintf(f.log, "%s: did not ingest %s in %s: %s\n", what, folderName(r.GetFolder()), m, r.GetReason())
			}
		}
		if err != nil && f.life.Err() == nil {
			fmt.Fprintf(f.log, "%s: ingesting %s: %v\n", what, m, err)
		}
	}
	f.ingested.Add(1)
}

// ingestChanged ingests each --ingest-mount over c's source, after the move c set off. The caller
// holds f.mu, as a move does.
func (f *follower) ingestChanged(ctx context.Context, what string, c mounts.Change) {
	if len(f.ingest) == 0 || f.mountsOf == nil {
		return
	}
	names, err := f.mountsOf(ctx, c.Source)
	if err != nil {
		fmt.Fprintf(f.log, "%s: %v\n", what, err)
		return
	}
	var hit []string
	for _, m := range f.ingest {
		if slices.Contains(names, m) {
			hit = append(hit, m)
		}
	}
	if len(hit) > 0 {
		f.ingestLocked(what, hit)
	}
}

// folderName is a proposal's folder for the log, "the root" for the mount's own.
func folderName(folder string) string {
	if folder == "" {
		return "the root"
	}
	return folder
}

// secretFlag reads the secret flag names, given as a secret reference such as env:NAME. An empty
// secret is an error.
func secretFlag(flag, ref string) ([]byte, error) {
	r, err := outbound.ParseSecretRef(ref)
	if err != nil {
		return nil, fmt.Errorf("%s %q: want env:NAME or file:/abs/path: %w", flag, ref, err)
	}
	s, err := r.Resolve()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", flag, err)
	}
	if s = strings.TrimSpace(s); s == "" {
		return nil, fmt.Errorf("%s %s is empty", flag, ref)
	}
	return []byte(s), nil
}

// githubHook answers a GitHub webhook delivery. A bad signature is 401, a ping or another event 200,
// and a push 202, after which the designs following the pushed ref move in the background.
func (f *follower) githubHook(secret []byte) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			http.Error(w, "a webhook delivery is a POST", http.StatusMethodNotAllowed)
			return
		}
		push, err := github.ParsePush(r, secret)
		switch {
		case errors.Is(err, github.ErrBadSignature):
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		case errors.Is(err, github.ErrPing), errors.Is(err, github.ErrNotPush):
			w.WriteHeader(http.StatusOK)
			return
		case errors.Is(err, mounts.ErrTooLarge):
			http.Error(w, err.Error(), http.StatusRequestEntityTooLarge)
			return
		case err != nil:
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		what := fmt.Sprintf("push to %s@%s", push.Source, push.Ref)
		f.run(what, func(ctx context.Context) ([]service.SourceMove, error) {
			if f.packs != nil {
				moves, err := f.packs.SourceChanged(ctx, push.Change)
				f.reportPacks(what, moves, err)
			}
			return f.designs.SourceChanged(ctx, push.Change)
		})
		w.WriteHeader(http.StatusAccepted)
	})
}

// graphHookPath is where Microsoft Graph sends a SharePoint mount's drive notifications (agni issue
// 1729). The auth gate lets it through without a token, since each notification's clientState
// proves it came from a subscription the server made.
const graphHookPath = "/hooks/msgraph"

// graphHook answers Microsoft Graph. A validation request, which Graph sends when a subscription is
// made, gets its token back. A notification gets 202 whatever it holds, as Graph asks, and one whose
// clientState is the server's moves the designs and packs that follow a folder in the changed drive.
func (f *follower) graphHook(clientState []byte) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if msgraph.AnswerValidation(w, r) {
			return
		}
		changes, err := msgraph.ParseNotification(r, string(clientState))
		switch {
		case errors.Is(err, msgraph.ErrBadClientState):
			w.WriteHeader(http.StatusAccepted)
			return
		case err != nil:
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		for _, c := range changes {
			what := "change in " + c.Source
			f.run(what, func(ctx context.Context) ([]service.SourceMove, error) {
				if f.packs != nil {
					moves, err := f.packs.SourceChanged(ctx, c)
					f.reportPacks(what, moves, err)
				}
				defer f.ingestChanged(ctx, what, c)
				return f.designs.SourceChanged(ctx, c)
			})
		}
		w.WriteHeader(http.StatusAccepted)
	})
}

// azureHookPath is where Event Grid sends a storage account's blob events (agni issue 1910). The
// auth gate lets it through without a token. Event Grid can't sign a delivery, so the endpoint the
// subscription names carries the server's secret as ?key=, and a delivery without it is refused.
const azureHookPath = "/hooks/azure"

// azureEventMaxBytes bounds one Event Grid delivery, which batches at most 5000 events of about 1 KB.
const azureEventMaxBytes = 8 << 20

// azureHook answers Event Grid. Its two subscription handshakes get their answers, and a batch of
// BlobCreated and BlobDeleted events moves the designs and packs that follow a prefix above each
// blob. A container has no refs, so each change is the source's default, as a SharePoint drive's is.
func (f *follower) azureHook(secret []byte) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if subtle.ConstantTimeCompare([]byte(r.URL.Query().Get("key")), secret) != 1 {
			http.Error(w, "the subscription's endpoint must carry this server's --azure-event-secret as ?key=", http.StatusUnauthorized)
			return
		}
		if azblob.ValidateOptions(w, r) {
			return
		}
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "OPTIONS, POST")
			http.Error(w, "an Event Grid delivery is a POST", http.StatusMethodNotAllowed)
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, azureEventMaxBytes+1))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if len(body) > azureEventMaxBytes {
			http.Error(w, "the delivery is too large", http.StatusRequestEntityTooLarge)
			return
		}
		d, err := azblob.ParseEventGrid(body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if d.Validation != "" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(azblob.ValidationResponse(d.Validation))
			return
		}
		for _, c := range d.Changes {
			c.Default = true
			what := "change in " + c.Source
			f.run(what, func(ctx context.Context) ([]service.SourceMove, error) {
				if f.packs != nil {
					moves, err := f.packs.SourceChanged(ctx, c)
					f.reportPacks(what, moves, err)
				}
				defer f.ingestChanged(ctx, what, c)
				return f.designs.SourceChanged(ctx, c)
			})
		}
		w.WriteHeader(http.StatusOK)
	})
}

// renewEvery is how often the server looks for Graph subscriptions near their end, and renewWithin
// is how near. Graph keeps a drive subscription about 29 days.
var (
	renewEvery  = 6 * time.Hour
	renewWithin = 3 * 24 * time.Hour
)

// renewSubscriptions renews the SharePoint mounts' Graph subscriptions now and every renewEvery
// until ctx ends (agni issue 1729). Behind a lease only the server holding it renews them, so
// replicas sharing a store renew each subscription once (agni issue 1827).
func renewSubscriptions(ctx context.Context, t *mountset.Table, clientState []byte, lease *records.Lease, log io.Writer) {
	renew := func() {
		if lease != nil {
			if held, err := lease.Hold(ctx); err != nil || !held {
				return
			}
		}
		if n, err := t.RenewSubscriptions(ctx, renewWithin, clientState, log); err != nil {
			fmt.Fprintf(log, "note: renewing Graph subscriptions: %v\n", err)
		} else if n > 0 {
			fmt.Fprintf(log, "renewed %d Graph subscriptions\n", n)
		}
	}
	renew()
	tick := time.NewTicker(renewEvery)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			renew()
		}
	}
}

// poll runs PollSources every interval until the server stops. Behind a lease it runs only the
// passes this server holds the lease for, and frees the lease as the server stops.
func (f *follower) poll(every time.Duration) {
	t := time.NewTicker(every)
	f.wg.Add(1)
	go func() {
		defer f.wg.Done()
		defer t.Stop()
		if f.lease != nil {
			defer func() { _ = f.lease.Release(context.WithoutCancel(f.life)) }()
		}
		for {
			select {
			case <-f.life.Done():
				return
			case <-t.C:
				asked := time.Now()
				if !f.turn() {
					continue
				}
				if f.turns != nil {
					f.turns(asked, time.Now())
				}
				f.polled.Add(1)
				f.mu.Lock()
				if f.packs != nil {
					moves, err := f.packs.PollSources(f.life)
					f.reportPacks("poll", moves, err)
				}
				moves, err := f.designs.PollSources(f.life)
				if len(f.ingest) > 0 {
					f.ingestLocked("poll", f.ingest)
				}
				f.mu.Unlock()
				f.report("poll", moves, err)
			}
		}
	}()
}

// turn reports whether this server polls this pass: always with no lease, and otherwise while it
// holds the lease. It logs when this server takes the polling over or hands it on.
func (f *follower) turn() bool {
	if f.lease == nil {
		return true
	}
	held, err := f.lease.Hold(f.life)
	if err != nil {
		if f.life.Err() == nil {
			fmt.Fprintf(f.log, "note: poll: reading the poll lease: %v\n", err)
		}
		held = false
	}
	if held != f.leading {
		f.leading = held
		if held {
			fmt.Fprintf(f.log, "poll: this server polls the linked sources now\n")
		} else {
			fmt.Fprintf(f.log, "poll: another server polls the linked sources now\n")
		}
	}
	return held
}

// run starts move in the background, after any move still running.
func (f *follower) run(what string, move func(context.Context) ([]service.SourceMove, error)) {
	f.wg.Add(1)
	go func() {
		defer f.wg.Done()
		f.mu.Lock()
		moves, err := move(f.life)
		f.mu.Unlock()
		f.report(what, moves, err)
	}()
}

// report logs one line per design a move touched, and the error that stopped it.
func (f *follower) report(what string, moves []service.SourceMove, err error) {
	for _, m := range moves {
		switch {
		case m.Synced:
			fmt.Fprintf(f.log, "%s: synced %s (%s)\n", what, m.Design, strings.Join(m.Artifacts, ", "))
		case m.Err != nil:
			fmt.Fprintf(f.log, "%s: marked %s (%s) newer at the source, since the sync failed: %v\n", what, m.Design, strings.Join(m.Artifacts, ", "), m.Err)
		default:
			fmt.Fprintf(f.log, "%s: marked %s (%s) newer at the source\n", what, m.Design, strings.Join(m.Artifacts, ", "))
		}
	}
	if err != nil {
		fmt.Fprintf(f.log, "%s: %v\n", what, err)
	}
}

// reportPacks logs one line per pack a move touched, and the error that stopped it.
func (f *follower) reportPacks(what string, moves []service.PackMove, err error) {
	for _, m := range moves {
		if m.Err != nil {
			fmt.Fprintf(f.log, "%s: could not move %s: %v\n", what, m.Pack, m.Err)
			continue
		}
		fmt.Fprintf(f.log, "%s: moved %s from %s to %s\n", what, m.Pack, shortVersion(m.From), shortVersion(m.To))
	}
	if err != nil {
		fmt.Fprintf(f.log, "%s: %v\n", what, err)
	}
}

// pollLeaseTerm is how long the poll lease lasts: three poll intervals, so a holder that misses
// one pass keeps its turn.
func pollLeaseTerm(every time.Duration) time.Duration { return 3 * every }
