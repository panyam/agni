package authgate_test

import (
	"context"
	"testing"
	"time"

	"golang.org/x/oauth2"

	"github.com/panyam/agni/internal/authgate"
	"github.com/panyam/agni/internal/records/recordstest"
)

// A sign-in one server keeps is read back by another sharing its store, with the same expiry,
// however many times it is read (agni issue 1827). oauth2's own JSON for a sign-in holds the
// expiry as seconds from now, which would push it later on every read.
func TestAStoredSignInReadsBackOnAnotherServerWithItsExpiry(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	a := authgate.StoreDevices(recordstest.At(t, dir))
	b := authgate.StoreDevices(recordstest.At(t, dir))
	// At least two seconds away, so both reads below come before it.
	expiry := time.Now().Add(3 * time.Second).Truncate(time.Second)
	da := &oauth2.DeviceAuthResponse{DeviceCode: "dc", UserCode: "ABCD-1234", VerificationURI: "https://example.com/device", Expiry: expiry, Interval: 5}
	if err := a.Put(ctx, "h1", da); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		got, err := b.Get(ctx, "h1")
		if err != nil || got == nil {
			t.Fatalf("b read %v, %v; want the sign-in a kept", got, err)
		}
		if got.DeviceCode != "dc" || got.UserCode != "ABCD-1234" || got.Interval != 5 || !got.Expiry.Equal(expiry) {
			t.Fatalf("b read %+v; want %+v", got, da)
		}
		time.Sleep(time.Second)
	}
	time.Sleep(time.Until(expiry) + 100*time.Millisecond)
	if got, err := b.Get(ctx, "h1"); err != nil || got != nil {
		t.Errorf("b read %v, %v past the expiry; want none", got, err)
	}
	if err := b.Delete(ctx, "h1"); err != nil {
		t.Fatal(err)
	}
	if got, _ := a.Get(ctx, "h1"); got != nil {
		t.Errorf("a still reads the sign-in b deleted")
	}
}

// Keeping a sign-in sweeps the ones that ran out, so a store holds no device code past its expiry
// for long.
func TestKeepingASignInSweepsTheOnesThatRanOut(t *testing.T) {
	ctx := context.Background()
	s := recordstest.New(t)
	d := authgate.StoreDevices(s)
	if err := d.Put(ctx, "old", &oauth2.DeviceAuthResponse{DeviceCode: "x", Expiry: time.Now().Add(-time.Minute)}); err != nil {
		t.Fatal(err)
	}
	if err := d.Put(ctx, "new", &oauth2.DeviceAuthResponse{DeviceCode: "y", Expiry: time.Now().Add(time.Minute)}); err != nil {
		t.Fatal(err)
	}
	es, err := s.List(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(es) != 1 || es[0].Name != "new" {
		t.Errorf("the store holds %v; want only the sign-in that hasn't run out", es)
	}
}
