package service

import (
	"errors"
	"fmt"

	"github.com/panyam/goapplib/storage/mounts"
)

// mountsErrs pairs each goapplib mounts sentinel with the service sentinel it means here.
var mountsErrs = []struct{ lib, svc error }{
	{mounts.ErrLFS, ErrFailedPrecondition},
	{mounts.ErrNotFound, ErrNotFound},
	{mounts.ErrExists, ErrAlreadyExists},
	{mounts.ErrInvalidArgument, ErrInvalidArgument},
	{mounts.ErrInvalidPath, ErrInvalidPath},
	{mounts.ErrFixed, ErrFailedPrecondition},
	{mounts.ErrInUse, ErrFailedPrecondition},
	{mounts.ErrReadOnly, ErrFailedPrecondition},
	{mounts.ErrNotLocal, ErrFailedPrecondition},
	{mounts.ErrConflict, ErrFailedPrecondition},
	{mounts.ErrTooLarge, ErrResourceExhausted},
	{mounts.ErrUnavailable, ErrUnavailable},
	{mounts.ErrPermissionDenied, ErrPermissionDenied},
}

// FromMounts wraps an error carrying a goapplib mounts sentinel in the service sentinel it means,
// such as mounts.ErrUnavailable in ErrUnavailable, and returns any other error as it is. An error
// that already carries a service sentinel keeps it. A host codes its errors from the service's
// sentinels, so a storage error that reached it unwrapped would otherwise read as the caller's
// mistake, as a bucket that reset its connection did (agni issue 2476).
func FromMounts(err error) error {
	if err == nil {
		return nil
	}
	for _, m := range mountsErrs {
		if errors.Is(err, m.svc) {
			return err
		}
	}
	for _, m := range mountsErrs {
		if errors.Is(err, m.lib) {
			return fmt.Errorf("%w: %w", m.svc, err)
		}
	}
	return err
}
