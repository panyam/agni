package service_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/service"
)

func TestAPlainDeleteOfADesignWithSuccessorsIsRefusedNamingThem(t *testing.T) {
	svc, _, dv0, dv1 := seriesDesigns(t)
	ctx := context.Background()
	d1 := save(t, svc, &webapi.Design{Series: dv0})
	d2 := save(t, svc, &webapi.Design{Series: dv0})
	e1 := save(t, svc, &webapi.Design{Series: dv1, Predecessor: d1.GetName()})
	board := save(t, svc, &webapi.Design{Series: dv1, Related: []*webapi.RelatedDesign{{Design: d2.GetName(), Kind: webapi.RelatedKind_RELATED_KIND_INCORPORATES}}})

	err := svc.DeleteDesign(ctx, &webapi.DeleteDesignRequest{Name: d1.GetName()})
	if !errors.Is(err, service.ErrFailedPrecondition) || !strings.Contains(err.Error(), d2.GetName()) || !strings.Contains(err.Error(), e1.GetName()) {
		t.Errorf("deleting @1, which @2 and DV1's first name as predecessor = %v; want it refused naming both", err)
	}
	err = svc.DeleteDesign(ctx, &webapi.DeleteDesignRequest{Name: d2.GetName()})
	if !errors.Is(err, service.ErrFailedPrecondition) || !strings.Contains(err.Error(), board.GetName()) {
		t.Errorf("deleting @2, which another design lists as related = %v; want it refused naming %s", err, board.GetName())
	}
	if _, err := svc.GetDesign(ctx, &webapi.GetDesignRequest{Name: d1.GetName()}); err != nil {
		t.Errorf("@1 after the refused delete = %v; want it kept", err)
	}
	if err := svc.DeleteDesign(ctx, &webapi.DeleteDesignRequest{Name: board.GetName()}); err != nil {
		t.Errorf("deleting a design nothing names = %v; want it deleted", err)
	}
}
