package game

import (
	"fmt"
	"sync"

	"github.com/google/uuid"
)

// pick_count.go — #5628 (S82 seam variable-target-counts): a target
// clause whose ceiling is read off ANOTHER target of the same spell.
// Reap:
//
//	"Return up to X target cards from your graveyard to your hand, where
//	 X is the number of black permanents target opponent controls as you
//	 cast this spell."
//
// CR 601.2b: "If the value of that variable is defined in the text of
// the spell by a choice that player would make later in the announcement
// or resolution of the spell, that player makes that choice at this time
// instead of that later time." So the opponent is chosen first, and the
// number of cards the caster may then target (CR 601.2c) is fixed by it.
//
// The clause names its anchor (TargetSpec.MaxFromPickSlot, a player
// clause of the same statement) and a registered rule
// (TargetSpec.MaxFromPick). The cast path binds the rule's answer into
// the announced clause copy's Max once the picks are filed
// (bindPickCountsLocked), before the count is checked; the view ships the
// answer for each player the anchor could name, so the picker narrows the
// ceiling once the anchor is picked; and the bot's enumerator binds it
// from each prefix of picks it builds.
//
// The rule is package state filled at init, keyed: data on the clause,
// not a func reachable from Game.

// PickCount names a registered pick-count rule. The zero value is no rule.
type PickCount struct{ key string }

// Key is the rule's registry key.
func (p PickCount) Key() string { return p.key }

// IsZero reports whether no rule is named.
func (p PickCount) IsZero() bool { return p.key == "" }

// PickCountFunc reads the ceiling off the player picked for the anchor
// clause. It is read-only and runs under g.mu, so it must not call a
// public locking accessor. A negative answer is read as 0.
type PickCountFunc func(g *Game, controller, picked uuid.UUID) int

var pickCounts = struct {
	sync.RWMutex
	byKey map[string]PickCountFunc
}{byKey: map[string]PickCountFunc{}}

// RegisterPickCount registers a pick-count rule under `key` and returns
// its name. Call it once, from a package-level var. Panics on an empty
// key, a nil function or a duplicate.
func RegisterPickCount(key string, fn PickCountFunc) PickCount {
	if key == "" {
		panic("game: RegisterPickCount with an empty key")
	}
	if fn == nil {
		panic(fmt.Sprintf("game: pick count %q has no function", key))
	}
	pickCounts.Lock()
	defer pickCounts.Unlock()
	if _, dup := pickCounts.byKey[key]; dup {
		panic(fmt.Sprintf("game: pick count %q registered twice", key))
	}
	pickCounts.byKey[key] = fn
	return PickCount{key: key}
}

// pickCountLocked is the rule's answer for the player `picked`; 0 for an
// unregistered key or a nil pick (the weaker reading).
//
// Caller must hold g.mu.
func (g *Game) pickCountLocked(rule PickCount, controller, picked uuid.UUID) int {
	if rule.IsZero() || picked == uuid.Nil {
		return 0
	}
	pickCounts.RLock()
	fn, ok := pickCounts.byKey[rule.key]
	pickCounts.RUnlock()
	if !ok {
		return 0
	}
	return max(fn(g, controller, picked), 0)
}

// PickCountForEffect is pickCountLocked for the protocol view, which
// quotes the ceiling each anchor pick would fix. Caller holds g.mu.
func (g *Game) PickCountForEffect(rule PickCount, controller, picked uuid.UUID) int {
	return g.pickCountLocked(rule, controller, picked)
}

// anchorPick is the one player ref the announcement names for the anchor
// clause of step `s`, or uuid.Nil.
func anchorPick(s AnnouncedClause, targets []TargetRef) uuid.UUID {
	var picked uuid.UUID
	n := 0
	for _, t := range targets {
		if t.Mode == s.Mode && t.Slot == s.Clause.MaxFromPickSlot && t.Kind == TargetPlayer {
			picked = t.ID
			n++
		}
	}
	if n != 1 {
		return uuid.Nil
	}
	return picked
}

// setPickCeiling writes a bound ceiling onto a clause copy: Min 0, Max n.
// Max 0 reads as unbounded everywhere else, so a ceiling below 1 ("up to
// 0 targets": an opponent with no black permanents) is held to a Max of 1
// with no zone and no player to pick from, so the only legal pick is
// none, as printed (bindMaxFromLocked's reading).
func setPickCeiling(c *TargetSpec, n int) {
	c.Min, c.Max = 0, max(n, 1)
	if n < 1 {
		c.Zones, c.Players = nil, false
	}
	c.MaxFromPick = PickCount{}
}

// bindPickCountsLocked fixes every MaxFromPick step's ceiling from the
// announcement's anchor pick (CR 601.2b, 601.2c). Called by the cast path
// once the picks are filed into their slots and before the counts are
// checked. A step whose anchor names no player is bound to none.
//
// Caller must hold g.mu.
func (g *Game) bindPickCountsLocked(steps []AnnouncedClause, controller uuid.UUID, targets []TargetRef) {
	for i := range steps {
		c := &steps[i].Clause
		if c.MaxFromPick.IsZero() {
			continue
		}
		setPickCeiling(c, g.pickCountLocked(c.MaxFromPick, controller, anchorPick(steps[i], targets)))
	}
}

// BindPickCountsForEffect is bindPickCountsLocked for the bot's
// enumerator, which binds a MaxFromPick step from each prefix of picks it
// builds, exactly as the cast path will. Caller holds g.mu.
func (g *Game) BindPickCountsForEffect(steps []AnnouncedClause, controller uuid.UUID, targets []TargetRef) {
	g.bindPickCountsLocked(steps, controller, targets)
}
