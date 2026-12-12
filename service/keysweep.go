package service

import (
	"context"
	"errors"
	"strings"
)

// keySnapshotPrefix starts every name keySnapshotName gives.
const keySnapshotPrefix = "snapshots/k-"

// SweepKeySnapshots deletes each record a board key keeps (see rememberKey, agni issue 2382) whose
// snapshot names a stored design, "designs/<id>", that stored no longer holds. It answers how many
// it deleted (agni issue 2395). A record for a design in a mounted folder stays, since the store
// can't see that one go. Deleting a record a viewer still holds a key for is safe: the viewer gets
// GetBoardLayers' NOT_FOUND, asks GetBoardCatalog again, and the replica that answers keeps the
// record again.
func SweepKeySnapshots(ctx context.Context, store SnapshotStore, stored func(ctx context.Context, name string) (bool, error)) (int, error) {
	names, err := store.List(ctx, keySnapshotPrefix)
	if err != nil {
		return 0, err
	}
	swept := 0
	for _, name := range names {
		def, err := store.Get(ctx, name)
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			return swept, err
		}
		design := def.GetDesign()
		if !strings.HasPrefix(design, designsNamePrefix) {
			continue
		}
		ok, err := stored(ctx, design)
		if err != nil {
			return swept, err
		}
		if ok {
			continue
		}
		if err := store.Delete(ctx, name); err != nil {
			return swept, err
		}
		swept++
	}
	return swept, nil
}
