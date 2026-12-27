package game

import (
	"slices"

	"github.com/google/uuid"
)

// delayed_removal.go — #7865: which waiting delayed triggers take
// permanents off the battlefield, and which permanents.
//
// "Sacrifice it at the beginning of the next end step" (Echoing Assault,
// Kiki-Jiki, Sneak Attack, blitz), "exile it" (unearth, Splinter Twin,
// warp) and "return it to its owner's hand" (dash) end a permanent's stay,
// and until then the wire said so only in the trigger's label. What a
// delayed trigger does is its Body key, so the fact is declared beside the
// key's registration (ADR 0126: declared, not read off text) and derived
// from it here. Nothing new is stored: DelayedTrigger, the snapshot and its
// recorded shape are unchanged, and a trigger restored from an older file
// is read by the same key.
//
// Only a body that removes the permanents every time it resolves with them
// still there is declared. One with a condition ("unless you have the
// city's blessing", "unless you pay") is not, and neither is a blink's
// return ("return the exiled card at the beginning of the next end step"),
// whose card is already in exile.

// DelayedRemoval is how a delayed trigger takes permanents away. The values
// are on the wire (protocol.DelayedRemovalView.How).
type DelayedRemoval string

const (
	// RemovedBySacrifice: the trigger's controller sacrifices them.
	RemovedBySacrifice DelayedRemoval = "sacrifice"
	// RemovedByExile: they are exiled, and this trigger does not return them.
	RemovedByExile DelayedRemoval = "exile"
	// RemovedToHand: they are returned to their owners' hands.
	RemovedToHand DelayedRemoval = "hand"
)

// delayedRemovalRow is one body's declaration. epochIsAmount is dash's and
// blitz's shape: Params.Amount is the ObjectEpoch of the card in Cards.
type delayedRemovalRow struct {
	how           DelayedRemoval
	epochIsAmount bool
}

// delayedRemovals is the declaration per body key: a table filled at init
// beside effectBodies, under the same lock, and never reached from a Game.
var delayedRemovals = map[string]delayedRemovalRow{}

// Removes declares that the body takes the permanents its trigger names off
// the battlefield, and returns r so it can follow the registration. The
// trigger names them in Params.Objects, else in Params.Object, else in Cards;
// one that names none is about its own source.
func (r BodyRef) Removes(how DelayedRemoval) BodyRef {
	return r.declareRemoval(delayedRemovalRow{how: how})
}

// removesAtAmountEpoch is Removes for a body that checks its Cards against
// the epoch in Params.Amount.
func (r BodyRef) removesAtAmountEpoch(how DelayedRemoval) BodyRef {
	return r.declareRemoval(delayedRemovalRow{how: how, epochIsAmount: true})
}

func (r BodyRef) declareRemoval(row delayedRemovalRow) BodyRef {
	if r.key == "" {
		panic("game: Removes on a body that is not registered")
	}
	effectRegistryMu.Lock()
	defer effectRegistryMu.Unlock()
	delayedRemovals[r.key] = row
	return r
}

// delayedRemovalOf is the declaration for a body key; its how is "" for none.
func delayedRemovalOf(key string) delayedRemovalRow {
	effectRegistryMu.RLock()
	defer effectRegistryMu.RUnlock()
	return delayedRemovals[resolveEffectAlias(key)]
}

// RemovalForView is what dt will take off the battlefield when its step
// begins, as the board stands: how, and the permanents. Empty for a trigger
// that removes nothing, one that waits for an event rather than a step, one
// that may not fire this turn (AfterThisTurn) or is bound to another turn
// or phase, and one a player may pay to cancel. A permanent that is a new
// object (CR 400.7), or that the trigger's controller can no longer
// sacrifice because another player controls it (CR 701.21a), is left out.
//
// Caller must hold g.mu.
func (g *Game) RemovalForView(dt *DelayedTrigger) (DelayedRemoval, []uuid.UUID) {
	if dt == nil || dt.At == "" || dt.PayToCancel != nil || dt.NotBeforeSeq > g.Turn.Seq || dt.OnExtraTurn != 0 || dt.OnPhaseID != 0 {
		return "", nil
	}
	row := delayedRemovalOf(dt.Body.Key())
	how := row.how
	if how == "" {
		return "", nil
	}
	var out []uuid.UUID
	add := func(id uuid.UUID, epoch int, sameObject bool) {
		c, ok := g.battlefieldCardLocked(id)
		if !ok || (sameObject && c.ObjectEpoch != epoch) || slices.Contains(out, id) {
			return
		}
		if how == RemovedBySacrifice && c.Controller != dt.Controller {
			return
		}
		out = append(out, id)
	}
	switch {
	case len(dt.Params.Objects) > 0:
		for _, o := range dt.Params.Objects {
			add(o.ID, o.Epoch, true)
		}
		// A listed card a pinned body has no pin for (delayed_pins.go).
		for _, id := range dt.Cards {
			if _, pinned := pinnedEpoch(dt.Params.Objects, id); !pinned {
				add(id, 0, false)
			}
		}
	case dt.Params.Object.ID != uuid.Nil:
		add(dt.Params.Object.ID, dt.Params.Object.Epoch, true)
	case len(dt.Cards) > 0:
		for _, id := range dt.Cards {
			add(id, dt.Params.Amount, row.epochIsAmount)
		}
	default:
		add(dt.SourceObject.ID, dt.SourceObject.Epoch, true)
	}
	if len(out) == 0 {
		return "", nil
	}
	return how, out
}
