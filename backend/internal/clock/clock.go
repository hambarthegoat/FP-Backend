// Package clock mengabstraksi waktu "sekarang" agar aturan waktu
// (review belum berlangsung, tenggat, pengingat) dapat diuji secara deterministik.
package clock

import (
	"sync"
	"time"
)

type Clock interface {
	Now() time.Time
}

// Real memakai jam sistem.
type Real struct{}

func (Real) Now() time.Time { return time.Now() }

// Fake adalah jam yang dikendalikan tes.
type Fake struct {
	mu sync.Mutex
	t  time.Time
}

func NewFake(t time.Time) *Fake { return &Fake{t: t} }

func (f *Fake) Now() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.t
}

func (f *Fake) Set(t time.Time) {
	f.mu.Lock()
	f.t = t
	f.mu.Unlock()
}

func (f *Fake) Advance(d time.Duration) {
	f.mu.Lock()
	f.t = f.t.Add(d)
	f.mu.Unlock()
}
