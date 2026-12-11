// Package presence holds the heartbeats of ADR 0213 §6 (#3313, slice 4):
// when each signed-in person last polled GET /me/friends, and whether
// their tab was visible. Memory only. Nothing here is ever written to
// the database, logged by person or put in a metric, and a restart
// forgets it all; the next poll rebuilds it.
//
// A visible beat counts for VisibleFor, a hidden one for HiddenFor,
// which covers the client's 2-minute hidden poll. A person with several
// tabs is on the site when any of them beat visibly within VisibleFor,
// and idle when none did but one beat (hidden) within HiddenFor.
package presence

import (
	"sync"
	"time"
)

const (
	// VisibleFor is how long a beat from a visible tab counts (§6).
	VisibleFor = 60 * time.Second
	// HiddenFor is how long a beat from a hidden tab counts (§6): the
	// most the server keeps a heartbeat, which the privacy page states.
	HiddenFor = 3 * time.Minute

	pruneEvery = time.Minute
)

// Seen is what the heartbeats say of one person.
type Seen int

const (
	// Gone: no beat that still counts.
	Gone Seen = iota
	// Idle: a hidden tab beat within HiddenFor, and no visible one
	// within VisibleFor.
	Idle
	// OnSite: a visible tab beat within VisibleFor.
	OnSite
)

type beat struct {
	visible time.Time // last beat from a visible tab
	hidden  time.Time // last beat from a hidden tab
}

// Beats is the heartbeat map. Safe for concurrent use. The zero value is
// not usable; use New.
type Beats struct {
	mu        sync.Mutex
	now       func() time.Time
	m         map[string]beat
	lastPrune time.Time
}

// New returns an empty map on the wall clock.
func New() *Beats { return &Beats{now: time.Now, m: map[string]beat{}} }

// SetClock replaces the clock, for tests.
func (b *Beats) SetClock(now func() time.Time) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.now = now
}

// Beat records a poll from user's tab. A nil map does nothing.
func (b *Beats) Beat(user string, visible bool) {
	if b == nil || user == "" {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	now := b.now()
	b.pruneLocked(now)
	e := b.m[user]
	if visible {
		e.visible = now
	} else {
		e.hidden = now
	}
	b.m[user] = e
}

// Seen is what the heartbeats say of user now.
func (b *Beats) Seen(user string) Seen {
	if b == nil {
		return Gone
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	return seenAt(b.m[user], b.now())
}

// SeenMany is Seen for each of users, under one lock.
func (b *Beats) SeenMany(users []string) map[string]Seen {
	out := make(map[string]Seen, len(users))
	if b == nil {
		return out
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	now := b.now()
	for _, u := range users {
		if e, ok := b.m[u]; ok {
			if s := seenAt(e, now); s != Gone {
				out[u] = s
			}
		}
	}
	return out
}

func seenAt(e beat, now time.Time) Seen {
	switch {
	case !e.visible.IsZero() && now.Sub(e.visible) < VisibleFor:
		return OnSite
	case !e.hidden.IsZero() && now.Sub(e.hidden) < HiddenFor:
		return Idle
	}
	return Gone
}

// Forget drops user's heartbeats. Account deletion calls it after its
// commit (ADR 0213 §10).
func (b *Beats) Forget(user string) {
	if b == nil {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.m, user)
}

// Len is how many people the map holds, for tests.
func (b *Beats) Len() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.m)
}

// pruneLocked drops every entry that no longer counts, at most once per
// pruneEvery, so the map holds only the last HiddenFor of beats.
func (b *Beats) pruneLocked(now time.Time) {
	if now.Sub(b.lastPrune) < pruneEvery {
		return
	}
	b.lastPrune = now
	for u, e := range b.m {
		if seenAt(e, now) == Gone {
			delete(b.m, u)
		}
	}
}
