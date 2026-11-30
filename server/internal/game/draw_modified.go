package game

import (
	"sort"
	"sync"

	"github.com/google/uuid"
)

// draw_modified.go — S82 (#5458): a draw replacement whose body DRAWS.
//
// Two printed shapes replace a draw with something that includes a draw:
//
//   - Breathstealer's Crypt: "If a player would draw a card, instead they
//     draw a card and reveal it. If it's a creature card, that player
//     discards it unless they pay 3 life."
//   - Enduring Renewal: "If you would draw a card, reveal the top card of
//     your library instead. If it's a creature card, put it into your
//     graveyard. Otherwise, draw a card."
//
// The draw in the body is the MODIFIED EVENT (CR 614.1a, 614.6). CR 614.5
// says the replacement that made it gets no second opportunity at it, but
// every other replacement that applies to a draw still does: a second
// Breathstealer's Crypt, a dredge, Enduring Renewal. So the body cannot
// call the raw draw (that would skip them) and cannot call an ordinary
// draw (that would apply it to itself forever).
//
// # The shape
//
// A body is a DrawInstead (draw_instead.go): applying the replacement
// cancels the draw and, once the window has settled, runs the body with
// `done`. The new DrawDone.DrawModified performs "draw a card" as the
// modified event: one individual draw for the same player, opened in its
// own CR 614 window as an amount replacement's descendant is (pendingDraw),
// INHERITING every replacement already applied to the replaced draw — this
// one included. So the replacement does not apply again (CR 614.5), every
// other one may, and the rest of the instruction follows it (CR 121.6b,
// 614.11a).
//
// "... and reveal it. If it's a creature card, ..." is about the card that
// modified draw actually draws. DrawModified takes a RIDER for it
// (RegisterDrawAfter): the descendant draw carries it, and once that draw
// has really drawn a card the rider runs with that card, before the rest
// of the instruction; it may queue a prompt and calls `done` when it has
// finished. A modified draw that is itself replaced (dredged, or replaced
// by a second Crypt) draws nothing of its own, and its riders pass on to
// the draw that replaced it, innermost first: two Crypts reveal the card
// twice and ask twice, which is what applying the second to the first's
// modified event means. A draw from an empty library draws nothing and
// runs no rider.
//
// Riders are registered keys plus a source card, plain data, so a frame
// holding them is a restore point.

// DrawAfterFunc is a rider on a modified draw: it runs, with g.mu held,
// once that draw has drawn `card`, and must run done (DrawDone.Run)
// exactly once when it has finished. `source` is the card the replacement
// belongs to.
type DrawAfterFunc func(g *Game, drawer, source, card uuid.UUID, done DrawDone) error

// DrawAfterRef names a registered DrawAfterFunc. The key is unexported, so
// the only way to hold one is RegisterDrawAfter.
type DrawAfterRef struct{ key string }

var (
	drawAfterMu     sync.RWMutex
	drawAfterBodies = map[string]DrawAfterFunc{}
)

// RegisterDrawAfter registers a rider under key. Idempotent for one key.
// An on-disk identity: never renamed, never reused.
func RegisterDrawAfter(key string, body DrawAfterFunc) DrawAfterRef {
	if key == "" || body == nil {
		panic("game.RegisterDrawAfter: a key and a body are required")
	}
	drawAfterMu.Lock()
	drawAfterBodies[key] = body
	drawAfterMu.Unlock()
	return DrawAfterRef{key: key}
}

// KnownDrawAfter reports whether a rider is registered under key.
func KnownDrawAfter(key string) bool {
	drawAfterMu.RLock()
	defer drawAfterMu.RUnlock()
	_, ok := drawAfterBodies[key]
	return ok
}

// drawAfterRun is one rider waiting on a draw: which body, and the card
// whose replacement it belongs to. Plain data.
type drawAfterRun struct {
	ref    DrawAfterRef
	source uuid.UUID
}

func (r drawAfterRun) body() DrawAfterFunc {
	if r.ref.key == "" {
		return nil
	}
	drawAfterMu.RLock()
	defer drawAfterMu.RUnlock()
	return drawAfterBodies[r.ref.key]
}

func copyDrawAfterRuns(in []drawAfterRun) []drawAfterRun {
	if len(in) == 0 {
		return nil
	}
	return append([]drawAfterRun(nil), in...)
}

// appliedToEventLocked is the CR 614.5 history of a replacement event, with
// `also` added: the effects that may not apply to its modified event.
// Sorted, so two captures of one state agree.
//
// Caller must hold g.mu.
func (g *Game) appliedToEventLocked(id ReplacementEventID, also ReplacementEffectID) []ReplacementEffectID {
	seen := map[ReplacementEffectID]bool{also: true}
	for eff, applied := range g.replacementsAppliedThisEvent[id] {
		if applied {
			seen[eff] = true
		}
	}
	out := make([]ReplacementEffectID, 0, len(seen))
	for eff := range seen {
		out = append(out, eff)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// DrawModified performs a draw-instead body's "draw a card": the replaced
// draw's modified event, for the same player, in its own CR 614 window,
// with every replacement already applied to the replaced draw barred from
// it (CR 614.5). `after`, when it names a rider, runs once that draw has
// drawn its card ("and reveal it ..."), ahead of the riders the replaced
// draw already carried. Then the rest of the instruction follows. It
// spends `done`: a body calls DrawModified OR Run, once.
//
// Caller must hold g.mu (write).
func (d DrawDone) DrawModified(g *Game, after DrawAfterRef, source uuid.UUID) error {
	p := d.take(g)
	if p == nil {
		return nil
	}
	drawer := p.drawer
	if drawer == uuid.Nil {
		drawer = p.actor
	}
	var riders []drawAfterRun
	if after.key != "" {
		riders = append(riders, drawAfterRun{ref: after, source: source})
	}
	riders = append(riders, p.replacedAfter...)
	next := pendingDraw{
		player:  drawer,
		count:   1,
		applied: append([]ReplacementEffectID(nil), p.replacedApplied...),
		after:   riders,
	}
	ev := p.event()
	ev.drawPending = append([]pendingDraw{next}, ev.drawPending...)
	return g.finishDrawTailLocked(ev)
}

// take returns the frame a DrawDone pays, forgetting a parked one so it is
// paid once. Nil when there is nothing (left) to pay.
//
// Caller must hold g.mu.
func (d DrawDone) take(g *Game) *parkedDraw {
	if d.id != uuid.Nil {
		p := g.parkedDraws[d.id]
		if p == nil {
			return nil
		}
		delete(g.parkedDraws, d.id)
		if len(g.parkedDraws) == 0 {
			g.parkedDraws = nil
		}
		return p
	}
	if d.frame == nil {
		return nil
	}
	return cloneParkedDraw(d.frame)
}

// runDrawRidersLocked pays a frame that still owes riders on the card just
// drawn: the first rider runs with a `done` that holds the rest, so a
// rider that asks holds every later rider and the rest of the instruction
// behind its prompt. With no riders left it pays the tail.
//
// Caller must hold g.mu (write).
func (g *Game) runDrawRidersLocked(p *parkedDraw) error {
	for len(p.riders) > 0 {
		r := p.riders[0]
		rest := cloneParkedDraw(p)
		rest.riders = copyDrawAfterRuns(p.riders[1:])
		if len(rest.riders) == 0 {
			rest.riderCard = uuid.Nil
		}
		body := r.body()
		if body == nil {
			p = rest
			continue
		}
		drawer := p.drawer
		if drawer == uuid.Nil {
			drawer = p.actor
		}
		return body(g, drawer, r.source, p.riderCard, DrawDone{frame: rest})
	}
	return g.finishDrawTailLocked(p.event())
}

// snapshotDrawAfterRuns writes riders as recorded bodies (key + source).
func snapshotDrawAfterRuns(in []drawAfterRun) []insteadRunSnapshot {
	if len(in) == 0 {
		return nil
	}
	out := make([]insteadRunSnapshot, 0, len(in))
	for _, r := range in {
		out = append(out, insteadRunSnapshot{Key: r.ref.key, Source: uuidPtrOrNil(r.source)})
	}
	return out
}

// restoreDrawAfterRuns rebuilds riders. A file written before them
// restores none.
func restoreDrawAfterRuns(in []insteadRunSnapshot) []drawAfterRun {
	if len(in) == 0 {
		return nil
	}
	out := make([]drawAfterRun, 0, len(in))
	for _, r := range in {
		out = append(out, drawAfterRun{ref: DrawAfterRef{key: r.Key}, source: uuidOrNil(r.Source)})
	}
	return out
}

// unknownDrawAfterKeys is checkEffectKeys' line for a rider this binary does
// not register: restored without it, "and reveal it ..." would never run.
func unknownDrawAfterKeys(in []insteadRunSnapshot) []string {
	var out []string
	for _, r := range in {
		if !KnownDrawAfter(r.Key) {
			out = append(out, "draw-after body "+r.Key)
		}
	}
	return out
}
