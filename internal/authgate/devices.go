package authgate

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"sync"
	"time"

	"golang.org/x/oauth2"

	"github.com/panyam/agni/internal/records"
)

// Devices keeps each device sign-in `agni login` started, by its handle, until it ends or runs out.
// The CLI starts a sign-in with one request and polls for its token with others. Behind several
// replicas those requests can reach different servers, so a deployment that runs more than one
// keeps them in its store (agni issue 1827).
type Devices interface {
	// Put keeps da under handle until da.Expiry.
	Put(ctx context.Context, handle string, da *oauth2.DeviceAuthResponse) error
	// Get returns the sign-in under handle, or nil when there is none or it ran out.
	Get(ctx context.Context, handle string) (*oauth2.DeviceAuthResponse, error)
	// Delete forgets the sign-in under handle. A handle with none is no error.
	Delete(ctx context.Context, handle string) error
}

// MemoryDevices keeps sign-ins in this process, as one server needs. A sign-in started here can
// only finish here.
func MemoryDevices() Devices { return &memoryDevices{m: map[string]*oauth2.DeviceAuthResponse{}} }

type memoryDevices struct {
	mu sync.Mutex
	m  map[string]*oauth2.DeviceAuthResponse
}

func (d *memoryDevices) Put(_ context.Context, handle string, da *oauth2.DeviceAuthResponse) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	for h, o := range d.m {
		if time.Now().After(o.Expiry) {
			delete(d.m, h)
		}
	}
	d.m[handle] = da
	return nil
}

func (d *memoryDevices) Get(_ context.Context, handle string) (*oauth2.DeviceAuthResponse, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	da := d.m[handle]
	if da == nil || time.Now().After(da.Expiry) {
		return nil, nil
	}
	return da, nil
}

func (d *memoryDevices) Delete(_ context.Context, handle string) error {
	d.mu.Lock()
	delete(d.m, handle)
	d.mu.Unlock()
	return nil
}

// StoreDevices keeps sign-ins as records in s, one per handle, so every server sharing s can
// finish a sign-in another one started. A record holds the provider's device code in the clear
// for the few minutes until the sign-in ends or runs out, and Put sweeps the ones that ran out.
func StoreDevices(s records.Store) Devices { return storeDevices{s} }

type storeDevices struct{ s records.Store }

// deviceRecord is a stored sign-in. It keeps the expiry as a time, since DeviceAuthResponse's own JSON
// holds it as seconds from now and would push it later on every read.
type deviceRecord struct {
	DeviceCode              string    `json:"device_code"`
	UserCode                string    `json:"user_code"`
	VerificationURI         string    `json:"verification_uri"`
	VerificationURIComplete string    `json:"verification_uri_complete,omitempty"`
	Expiry                  time.Time `json:"expiry"`
	Interval                int64     `json:"interval,omitempty"`
}

func (d storeDevices) Put(ctx context.Context, handle string, da *oauth2.DeviceAuthResponse) error {
	if es, err := d.s.List(ctx, ""); err == nil {
		for _, e := range es {
			if old, err := d.get(ctx, e.Name); err == nil && old != nil && time.Now().After(old.Expiry) {
				_ = d.s.Delete(ctx, e.Name)
			}
		}
	}
	b, err := json.Marshal(deviceRecord{DeviceCode: da.DeviceCode, UserCode: da.UserCode, VerificationURI: da.VerificationURI,
		VerificationURIComplete: da.VerificationURIComplete, Expiry: da.Expiry, Interval: da.Interval})
	if err != nil {
		return err
	}
	return d.s.Put(ctx, handle, b)
}

func (d storeDevices) Get(ctx context.Context, handle string) (*oauth2.DeviceAuthResponse, error) {
	da, err := d.get(ctx, handle)
	if err != nil || da == nil || time.Now().After(da.Expiry) {
		return nil, err
	}
	return da, nil
}

func (d storeDevices) get(ctx context.Context, handle string) (*oauth2.DeviceAuthResponse, error) {
	if records.CheckKey(handle) != nil {
		return nil, nil
	}
	b, err := d.s.Get(ctx, handle)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var r deviceRecord
	if err := json.Unmarshal(b, &r); err != nil {
		return nil, err
	}
	return &oauth2.DeviceAuthResponse{DeviceCode: r.DeviceCode, UserCode: r.UserCode, VerificationURI: r.VerificationURI,
		VerificationURIComplete: r.VerificationURIComplete, Expiry: r.Expiry, Interval: r.Interval}, nil
}

func (d storeDevices) Delete(ctx context.Context, handle string) error {
	if records.CheckKey(handle) != nil {
		return nil
	}
	if err := d.s.Delete(ctx, handle); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}
