package game

import (
	"slices"

	"github.com/google/uuid"
)

// autotap_held_leaving.go — tap47 (#8166): the card a hand ability spends
// is not held.
//
// The held-card judge is handed the spell a cast pays for (paidCard) and
// leaves it out, but an activation names no spell, so paying for an
// ability that takes its own card out of the hand still counted that card
// as held at its printed cost. Cycling Miscalculation ({2}) beside three
// Plains, an Island and a held {W}{W} kept the Island "for" Miscalculation,
// which the cost was about to discard, and tapped two Plains whenever the
// Island came last in the board's order: the {W}{W} was stranded.
//
// The activation's spend context now says when the ability moves its
// source out of the zone it is activated from (sourceLeaves): a discard or
// exile of itself, putting it on the bottom of the library, or ninjutsu,
// which puts it onto the battlefield. Every other hand ability (forecast's
// reveal) leaves the card where it is, and it is still weighed. ORDERING
// ONLY, under ADR 0136's held-cards rules.

// WithSourceLeaving is the activation's spend context, marked when `ab`,
// activated out of `zone`, takes its own source card out of that zone, so
// the held-card judge stops weighing that card (#8166, heldCardsForWish). A battlefield
// ability is never marked: the judge weighs no card there.
func (ctx ManaSpendContext) WithSourceLeaving(ab ActivatedAbilityShape, zone ZoneKind) ManaSpendContext {
	if zone == ZoneBattlefield || zone == "" {
		return ctx
	}
	ctx.sourceLeaves = ab.Cost.DiscardSelf || ab.Cost.ExileSelf || ab.Cost.BottomSelf || ab.Ninjutsu
	return ctx
}

// heldCardsForWish is heldCardsFor for the payment `wish` belongs to:
// the spell it casts left out, and the card its ability moves out of the
// hand (leavingCard).
func heldCardsForWish(g *Game, controller uuid.UUID, wish *autoTapWish) []heldCard {
	held := wish.withoutSpentHeld(heldCardsFor(g, controller, wish.paidCard()))
	held = wish.onlyFloatFor(held) // own-pool, #10161
	leaving := wish.leavingCard()
	if leaving == uuid.Nil {
		return held
	}
	// tap85: a channel land's held ability names its land as abilitySource.
	return slices.DeleteFunc(held, func(h heldCard) bool {
		return h.card == leaving || (h.zone == ZoneHand && h.abilitySource == leaving)
	})
}

// leavingCard is the card this payment's ability is about to move out of
// the payer's hand (or another zone the judge reads), uuid.Nil for any
// other payment.
func (w *autoTapWish) leavingCard() uuid.UUID {
	if w == nil || w.spend.Purpose != SpendPurposeActivate || !w.spend.sourceLeaves {
		return uuid.Nil
	}
	return w.spend.Object
}

// SourceLeavesForTest reports whether WithSourceLeaving marks `ab`
// activated out of `zone`. For tests outside the package.
func SourceLeavesForTest(ab ActivatedAbilityShape, zone ZoneKind) bool {
	return ManaSpendContext{Purpose: SpendPurposeActivate}.WithSourceLeaving(ab, zone).sourceLeaves
}
