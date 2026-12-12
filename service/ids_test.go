package service_test

import (
	"context"
	"errors"
	"regexp"
	"testing"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/service"
)

// An assigned id is its kind's letter and seven more of base32's lowercase letters and digits.
var (
	assignedProject = regexp.MustCompile(`^projects/p[a-z2-7]{7}$`)
	assignedDesign  = regexp.MustCompile(`^designs/d[a-z2-7]{7}$`)
	// assignedSeriesName is the series the server makes for a design created with none.
	assignedSeriesName = regexp.MustCompile(`^series/s[a-z2-7]{7}$`)
)

func TestTheServerAssignsAProjectIDWhenTheRequestGivesNone(t *testing.T) {
	ctx := context.Background()
	svc := service.NewProjectService(nil).WithRecords(service.NewMemProjectRecords())
	a, err := svc.CreateProject(ctx, &webapi.CreateProjectRequest{Project: &webapi.Project{Title: "MotherBoard"}})
	if err != nil {
		t.Fatal(err)
	}
	b, err := svc.CreateProject(ctx, &webapi.CreateProjectRequest{Project: &webapi.Project{Title: "MotherBoard"}})
	if err != nil {
		t.Fatal(err)
	}
	if !assignedProject.MatchString(a.GetName()) || !assignedProject.MatchString(b.GetName()) || a.GetName() == b.GetName() {
		t.Errorf("created %s and %s, want two distinct names like projects/p7k2qd9x", a.GetName(), b.GetName())
	}
	if a.GetTitle() != "MotherBoard" {
		t.Errorf("title = %q, want MotherBoard", a.GetTitle())
	}
	if _, err := svc.CreateProject(ctx, &webapi.CreateProjectRequest{ProjectId: "bench"}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateProject(ctx, &webapi.CreateProjectRequest{ProjectId: "bench"}); !errors.Is(err, service.ErrAlreadyExists) {
		t.Errorf("a given id taken already = %v, want ErrAlreadyExists", err)
	}
}

func TestTheServerAssignsADesignIDWhenTheRequestGivesNone(t *testing.T) {
	ctx := context.Background()
	svc, _, _ := designService(t)
	d, err := svc.CreateDesign(ctx, &webapi.CreateDesignRequest{Design: &webapi.Design{Title: "Jetson"}})
	if err != nil {
		t.Fatal(err)
	}
	if !assignedDesign.MatchString(d.GetName()) || d.GetTitle() != "Jetson" {
		t.Errorf("created %s titled %q, want a name like designs/d81c5w3k titled Jetson", d.GetName(), d.GetTitle())
	}
	if got, err := svc.GetDesign(ctx, &webapi.GetDesignRequest{Name: d.GetName()}); err != nil || got.GetName() != d.GetName() {
		t.Errorf("GetDesign(%s) = %v, %v", d.GetName(), got, err)
	}
}

func TestNewIDRetriesAnIDAlreadyTaken(t *testing.T) {
	taken := 0
	id, err := service.CreateWithID("", 'p', func(id string) error {
		if taken < 2 {
			taken++
			return service.ErrAlreadyExists
		}
		return nil
	})
	if err != nil || len(id) != 8 || id[0] != 'p' || taken != 2 {
		t.Errorf("CreateWithID = %q, %v after %d collisions; want a fresh p id on the third try", id, err, taken)
	}
	if _, err := service.CreateWithID("bench", 'p', func(string) error { return service.ErrAlreadyExists }); !errors.Is(err, service.ErrAlreadyExists) {
		t.Errorf("a given id taken = %v, want ErrAlreadyExists with no retry", err)
	}
}
