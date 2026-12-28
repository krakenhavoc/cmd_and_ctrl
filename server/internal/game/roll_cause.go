package game

import (
	"sort"

	"github.com/google/uuid"
)

// roll_cause.go — what made a player roll a die, and the last-known
// information a copy of it needs (Goblin Blastronauts, S82 gap11 k016,
// #6479, owner answer Q30 (a)):
//
//	"Whenever you roll a 6, you may copy the spell, ability, or Attraction
//	 visit that caused you to roll that die. You may choose new targets
//	 for the copy."
//
// The owner's Q30 (a) reading: rolling to visit is a turn-based action
// that does not use the stack (CR 505.5, 701.52a), so you copy each visit
// ability that triggered from that roll (CR 702.159a), prize included,
// and may choose new targets. For a spell or ability, it is copied from
// last-known information if it has already left the stack (CR 608.2h).
//
// Three pieces carry it, all plain data:
//
//   - DiceRoll.Cause, stamped as a roll enters the dice door
//     (RollDiceThenForEffect) and carried on every EventRollDie it makes
//     as Event.RollCause: the spell or ability resolving when the roll was
//     instructed (or the ability whose cost is the roll), or "a roll to
//     visit" for the CR 505.5 turn-based action. A roll nothing instructed
//     (the planar die, CR 901.9) has no cause.
//   - The last-known record of the cause. A spell is remembered in
//     Game.lastKnownStack as it rolls (stack_lki.go). An ability is
//     remembered here, in Game.lastKnownAbilities, as its on-disk mirror,
//     so the record holds no func and a restore rebuilds it from its
//     catalog row the way a live stack item is rebuilt. Visit abilities
//     are remembered as they leave the stack (resolved or countered), and
//     every other ability as it is countered, for "copy that ability"
//     (CopyLastKnownAbilityForEffect, #9429).
//   - Event.RollSeq on EventRollToVisit and EventVisitAttraction: the Seq
//     of the EventRollDie of that roll, so "each visit ability that
//     triggered from that roll" is the visit items whose triggering event
//     carries it.
//
// The records live for the turn and are cleared with lastKnownStack: an
// ability that copies one is on the stack while it does, and the stack
// empties before a turn can end.

// The kinds of RollCause.
const (
	// RollCauseSpell is a spell: Object is its card's instance ID.
	RollCauseSpell = "spell"
	// RollCauseAbility is an activated or triggered ability: Object is its
	// stack item's ID.
	RollCauseAbility = "ability"
	// RollCauseVisit is the CR 505.5 roll to visit; Object is nil, and the
	// visit abilities are found through Event.RollSeq.
	RollCauseVisit = "visit"
)

// RollCause names what made a player roll a die.
type RollCause struct {
	Kind   string    `json:"kind"`
	Object uuid.UUID `json:"object"`
}

// rollCauseLocked is the cause of the roll `r` as it enters the dice
// door, or nil when nothing caused it. A spell or ability cause is
// remembered (last-known information) as it stands now.
//
// Caller must hold g.mu.
func (g *Game) rollCauseLocked(r DiceRoll) *RollCause {
	if r.Then.Ref == rollCostTail && len(r.Then.Carry) > 0 {
		// "Roll a d8" in an activation cost: the ability is already on
		// the stack (dice_cost.go).
		id := r.Then.Carry[0]
		if item := g.StackMeta[id]; item != nil {
			g.rememberAbilityLocked(item)
		}
		return &RollCause{Kind: RollCauseAbility, Object: id}
	}
	if res := g.resolving; res != nil && res.item != nil {
		if res.hasCard {
			g.rememberSpellLocked(res.card, res.item)
			return &RollCause{Kind: RollCauseSpell, Object: res.card.InstanceID}
		}
		g.rememberAbilityLocked(res.item)
		return &RollCause{Kind: RollCauseAbility, Object: res.item.ID}
	}
	if r.Then.Ref == rollToVisitTail {
		return &RollCause{Kind: RollCauseVisit}
	}
	return nil
}

// rememberAbilityLocked records the ability item as it stands, for the
// turn. An item with no catalog row (no Body) cannot be rebuilt from data
// and is not recorded.
//
// Caller must hold g.mu.
func (g *Game) rememberAbilityLocked(item *StackItem) {
	if item == nil || item.Kind == StackItemSpell || item.Body == "" {
		return
	}
	snap := snapshotStackItem(g, item, &ContinuationCensus{})
	if g.lastKnownAbilities == nil {
		g.lastKnownAbilities = make(map[uuid.UUID]stackItemSnapshot)
	}
	g.lastKnownAbilities[item.ID] = snap
}

// rememberLeavingVisitLocked records a visit ability (CR 702.159a) as it
// leaves the stack by resolving: one triggered from a roll to visit
// (Event.RollSeq set) by the Attraction it is printed on. No other ability
// needs a record there: an effect that copies "that ability" is above it on
// the stack, and any question it asks holds the table until it is answered.
// counterAbilityLocked records every ability.
//
// Caller must hold g.mu.
func (g *Game) rememberLeavingVisitLocked(item *StackItem) {
	if isVisitAbilityItem(item) {
		g.rememberAbilityLocked(item)
	}
}

// isVisitAbilityItem reports whether the item is an Attraction's visit
// ability, triggered by a roll to visit: the Attraction's own trigger on
// its own EventVisitAttraction.
func isVisitAbilityItem(item *StackItem) bool {
	return item != nil && item.Kind == StackItemTriggered && item.Trigger != nil &&
		item.Trigger.Event.Kind == EventVisitAttraction && item.Trigger.Event.RollSeq != 0 &&
		item.Trigger.Event.CardID == item.SourceCardID
}

// lastKnownAbilityLocked rebuilds the recorded ability `itemID`, and
// false when the turn has no record of it or its catalog row is gone.
//
// Caller must hold g.mu.
func (g *Game) lastKnownAbilityLocked(itemID uuid.UUID) (*StackItem, bool) {
	snap, ok := g.lastKnownAbilities[itemID]
	if !ok {
		return nil, false
	}
	item, found := restoreStackItem(&snap)
	if !found || item == nil || item.Effect == nil {
		return nil, false
	}
	return item, true
}

// lastRollSeqLocked is the Seq of the most recent EventRollDie `player`
// rolled, or 0. Read by a roll's own tail, which runs right after the
// roll is announced.
//
// Caller must hold g.mu.
func (g *Game) lastRollSeqLocked(player uuid.UUID) uint64 {
	for i := len(g.Events) - 1; i >= 0; i-- {
		if ev := g.Events[i]; ev.Kind == EventRollDie && ev.Actor == player {
			return ev.Seq
		}
	}
	return 0
}

// CopyRollCauseForEffect is Goblin Blastronauts' copy: `controller`
// copies what caused the roll `roll` (an EventRollDie carrying a
// RollCause), and may choose new targets for each copy (CR 707.10c).
//
//   - A spell is copied from the stack, or from its last-known
//     information if it has left (CopyLastKnownSpellForEffect).
//   - An ability is copied from the stack, or from its record here.
//   - A roll to visit copies each visit ability that triggered from that
//     roll, on the stack or from its record, in the order they triggered.
//
// It reports how many copies it made or offered. A roll with no cause,
// and a cause with no record, copy nothing.
//
// Caller must hold g.mu.
func (g *Game) CopyRollCauseForEffect(roll Event, controller uuid.UUID) int {
	c := roll.RollCause
	if c == nil {
		return 0
	}
	switch c.Kind {
	case RollCauseSpell:
		if g.CopyLastKnownSpellForEffect(c.Object, controller, true, nil) == nil {
			return 1
		}
	case RollCauseAbility:
		if g.copyAbilityOrLastKnownLocked(c.Object, controller) {
			return 1
		}
	case RollCauseVisit:
		n := 0
		for _, id := range g.visitsFromRollLocked(roll.Seq) {
			if g.copyAbilityOrLastKnownLocked(id, controller) {
				n++
			}
		}
		return n
	}
	return 0
}

// copyAbilityOrLastKnownLocked copies the ability `itemID` from the stack
// when it is there, else from its record.
//
// Caller must hold g.mu.
func (g *Game) copyAbilityOrLastKnownLocked(itemID, controller uuid.UUID) bool {
	return g.CopyLastKnownAbilityForEffect(itemID, controller, true) == nil
}

// visitsFromRollLocked is the visit abilities that triggered from the roll
// whose EventRollDie has Seq `rollSeq`, on the stack or recorded, in the
// order they triggered.
//
// Caller must hold g.mu.
func (g *Game) visitsFromRollLocked(rollSeq uint64) []uuid.UUID {
	if rollSeq == 0 {
		return nil
	}
	type visit struct {
		id  uuid.UUID
		seq uint64
	}
	seen := map[uuid.UUID]bool{}
	var out []visit
	for id, item := range g.StackMeta {
		if isVisitAbilityItem(item) && item.Trigger.Event.RollSeq == rollSeq {
			out = append(out, visit{id, item.Seq})
			seen[id] = true
		}
	}
	for id, snap := range g.lastKnownAbilities {
		if seen[id] || snap.Trigger == nil {
			continue
		}
		if ev := snap.Trigger.Event; ev.Kind == EventVisitAttraction && ev.RollSeq == rollSeq && ev.CardID == snap.SourceCardID {
			out = append(out, visit{id, snap.Seq})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].seq != out[j].seq {
			return out[i].seq < out[j].seq
		}
		return out[i].id.String() < out[j].id.String()
	})
	ids := make([]uuid.UUID, len(out))
	for i, v := range out {
		ids[i] = v.id
	}
	return ids
}

// lastKnownAbilitySnapshot is one Game.lastKnownAbilities entry on disk:
// the stack item ID it is filed under and the item's mirror.
type lastKnownAbilitySnapshot struct {
	Key  uuid.UUID         `json:"key"`
	Item stackItemSnapshot `json:"item"`
}

// snapshotLastKnownAbilities is the capture half of
// Game.lastKnownAbilities, sorted by key.
func snapshotLastKnownAbilities(m map[uuid.UUID]stackItemSnapshot) []lastKnownAbilitySnapshot {
	if len(m) == 0 {
		return nil
	}
	out := make([]lastKnownAbilitySnapshot, 0, len(m))
	for k, s := range m {
		out = append(out, lastKnownAbilitySnapshot{Key: k, Item: s})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key.String() < out[j].Key.String() })
	return out
}

// restoreLastKnownAbilities is the restore half.
func restoreLastKnownAbilities(in []lastKnownAbilitySnapshot) map[uuid.UUID]stackItemSnapshot {
	if len(in) == 0 {
		return nil
	}
	out := make(map[uuid.UUID]stackItemSnapshot, len(in))
	for _, e := range in {
		out[e.Key] = e.Item
	}
	return out
}

// cloneLastKnownAbilities copies the record for Clone. Its values are
// never written after they are stored.
func cloneLastKnownAbilities(src map[uuid.UUID]stackItemSnapshot) map[uuid.UUID]stackItemSnapshot {
	if len(src) == 0 {
		return nil
	}
	out := make(map[uuid.UUID]stackItemSnapshot, len(src))
	for k, v := range src {
		out[k] = v
	}
	return out
}

// copyRollCause copies a cause, so no two events share one.
func copyRollCause(c *RollCause) *RollCause {
	if c == nil {
		return nil
	}
	out := *c
	return &out
}
