package lobby

// friend_grants.go is the memory half of ADR 0213 §8 (slice 5, #3313):
// in-app invites and asks to join or watch. Nothing here is written to
// the database, logged by person or put in a metric. A restart forgets
// it all, which costs the invites and asks still pending (§8, "What it
// costs").
//
//   - A grant is an in-app invite: "invitee may take a seat at game" (or
//     "may watch game"), from inviter. It is the credential POST
//     /games/{id}/join and POST /games/{id}/spectate take with
//     "via": "friend" in place of an invite token, so it needs no invite
//     plaintext and works on a table restored after a restart. It lasts
//     GrantTTL; a seat grant also ends when the table starts or fills,
//     which the routes check against the table each time they read one.
//   - An ask is "from would like to join (or watch) you at game", sent to
//     a friend from their presence. It lasts AskTTL. Answering it with
//     Accept makes a grant; Ignore drops it, and the asker is not told.
//
// Account deletion drops every grant and ask that names the person, on
// either side (Presence.Forget). A block drops the ones between the two
// people (dropPair).

import (
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"
)

// GrantKind is what a grant or an ask is for.
type GrantKind string

const (
	// GrantSeat is a seat at a table in the lobby.
	GrantSeat GrantKind = "seat"
	// GrantWatch is watching a table, as any spectator does.
	GrantWatch GrantKind = "watch"
)

// Valid reports whether k is one of the two kinds.
func (k GrantKind) Valid() bool { return k == GrantSeat || k == GrantWatch }

const (
	// GrantTTL is how long an in-app invite lasts (§8: 30 minutes).
	GrantTTL = 30 * time.Minute
	// AskTTL is how long an ask to join or watch lasts (§8: 10 minutes).
	AskTTL = 10 * time.Minute
	// maxGrantsPerInviter caps the live invites one person has out, so
	// the memory a person can fill is bounded.
	maxGrantsPerInviter = 40
	// maxAsksPerAsker caps the live asks one person has out.
	maxAsksPerAsker = 10
)

// friendGrant is one in-app invite.
type friendGrant struct {
	Game    uuid.UUID
	Invitee uuid.UUID
	Inviter uuid.UUID
	Kind    GrantKind
	At      time.Time
}

// friendAsk is one ask to join or watch.
type friendAsk struct {
	From uuid.UUID
	To   uuid.UUID
	Game uuid.UUID
	Kind GrantKind
	At   time.Time
}

type grantKey struct {
	game, invitee uuid.UUID
	kind          GrantKind
}

type askKey struct{ from, to uuid.UUID }

// friendGrants holds the grants and asks. Safe for concurrent use. Every
// method takes the time, so a test drives it with a fixed clock.
type friendGrants struct {
	mu     sync.Mutex
	grants map[grantKey]friendGrant
	asks   map[askKey]friendAsk
}

func newFriendGrants() *friendGrants {
	return &friendGrants{grants: map[grantKey]friendGrant{}, asks: map[askKey]friendAsk{}}
}

func (f *friendGrants) pruneLocked(now time.Time) {
	for k, g := range f.grants {
		if now.Sub(g.At) >= GrantTTL {
			delete(f.grants, k)
		}
	}
	for k, a := range f.asks {
		if now.Sub(a.At) >= AskTTL {
			delete(f.asks, k)
		}
	}
}

// errTooManyOut is what grant and ask answer past their caps.
type errTooManyOut struct{}

func (errTooManyOut) Error() string { return "too many invites or asks waiting" }

// grant records an invite, replacing (and renewing) one already there
// for the same table, person and kind.
func (f *friendGrants) grant(g friendGrant) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.pruneLocked(g.At)
	k := grantKey{g.Game, g.Invitee, g.Kind}
	if _, renew := f.grants[k]; !renew {
		n := 0
		for _, x := range f.grants {
			if x.Inviter == g.Inviter {
				n++
			}
		}
		if n >= maxGrantsPerInviter {
			return errTooManyOut{}
		}
	}
	f.grants[k] = g
	return nil
}

// lookup is the live grant for invitee at game of kind.
func (f *friendGrants) lookup(game, invitee uuid.UUID, kind GrantKind, now time.Time) (friendGrant, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.pruneLocked(now)
	g, ok := f.grants[grantKey{game, invitee, kind}]
	return g, ok
}

// take removes the grant once it has been used.
func (f *friendGrants) take(game, invitee uuid.UUID, kind GrantKind) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.grants, grantKey{game, invitee, kind})
}

// dropInvites removes every grant invitee holds at game: Not now.
func (f *friendGrants) dropInvites(game, invitee uuid.UUID) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	found := false
	for _, kind := range []GrantKind{GrantSeat, GrantWatch} {
		k := grantKey{game, invitee, kind}
		if _, ok := f.grants[k]; ok {
			delete(f.grants, k)
			found = true
		}
	}
	return found
}

// invitesFor lists invitee's live grants, newest first.
func (f *friendGrants) invitesFor(invitee uuid.UUID, now time.Time) []friendGrant {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.pruneLocked(now)
	var out []friendGrant
	for _, g := range f.grants {
		if g.Invitee == invitee {
			out = append(out, g)
		}
	}
	slices.SortFunc(out, func(a, b friendGrant) int { return b.At.Compare(a.At) })
	return out
}

// ask records an ask from one person to another. A second ask between
// the same two replaces the first; renewed reports that one was there
// for the same table and kind.
func (f *friendGrants) ask(a friendAsk) (renewed bool, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.pruneLocked(a.At)
	k := askKey{a.From, a.To}
	if old, ok := f.asks[k]; ok {
		if old.Game == a.Game && old.Kind == a.Kind {
			return true, nil
		}
	} else {
		n := 0
		for _, x := range f.asks {
			if x.From == a.From {
				n++
			}
		}
		if n >= maxAsksPerAsker {
			return false, errTooManyOut{}
		}
	}
	f.asks[k] = a
	return false, nil
}

// asksTo lists the live asks to a person, newest first.
func (f *friendGrants) asksTo(to uuid.UUID, now time.Time) []friendAsk {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.pruneLocked(now)
	var out []friendAsk
	for _, a := range f.asks {
		if a.To == to {
			out = append(out, a)
		}
	}
	slices.SortFunc(out, func(a, b friendAsk) int { return b.At.Compare(a.At) })
	return out
}

// takeAsk removes and returns the live ask from one person to another.
func (f *friendGrants) takeAsk(from, to uuid.UUID, now time.Time) (friendAsk, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.pruneLocked(now)
	k := askKey{from, to}
	a, ok := f.asks[k]
	if ok {
		delete(f.asks, k)
	}
	return a, ok
}

// dropPair removes every grant and ask between two people, either way:
// a block ends them (§3).
func (f *friendGrants) dropPair(a, b uuid.UUID) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for k, g := range f.grants {
		if (g.Inviter == a && g.Invitee == b) || (g.Inviter == b && g.Invitee == a) {
			delete(f.grants, k)
		}
	}
	delete(f.asks, askKey{a, b})
	delete(f.asks, askKey{b, a})
}

// forget removes everything that names user, on either side.
func (f *friendGrants) forget(user uuid.UUID) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for k, g := range f.grants {
		if g.Inviter == user || g.Invitee == user {
			delete(f.grants, k)
		}
	}
	for k, a := range f.asks {
		if a.From == user || a.To == user {
			delete(f.asks, k)
		}
	}
}
