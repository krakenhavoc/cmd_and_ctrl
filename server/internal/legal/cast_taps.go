package legal

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// cast_taps.go — #7706: a convoke (CR 702.51a) or improvise
// (CR 702.126a) cast that mana alone can't pay is offered once with the
// permanents it taps.
//
// Before this the package enumerated no tap payments for a cast, so
// such a spell was never a move: the bot never convoked, and the
// client, whose hand gate is a scan of this list, greyed the card out
// and gave it no click, so a player never reached the convoke picker
// either.
//
// ONE payment, and only where it is needed. A cast that mana alone pays
// is offered exactly as before, with no taps: tapping a creature for
// convoke is the caster's choice (the client's picker), and a bot that
// spends its blockers to save mana is a policy question this package
// does not answer. The payment walks waterbend's payment order (#1310,
// waterbend.go: free non-mana artifacts first, then creatures that make
// no mana, then mana sources, each tier in the seat's fuel order), keeps
// each permanent whose tap lowers what is owed, and stops as soon as the
// rest is payable, never past CastSpell's tap budget. The arithmetic is
// the engine's (game.CastCostAfterTapsForEffect over the priced cost,
// convoke's colour matching included), and the taps are kept out of the
// cast's auto-tap (castTaps in canPayExcluding), so every move offered
// is one CastSpell accepts (#544).
//
// Not offered for: an {X} spell (Chord of Calling), whose X and taps
// would have to be solved together; an alternative cost, an additional
// cost, a hand exile or a "tap any number" cost, whose own payments may
// name the same permanents; and a cast whose tap cost is a waterbend,
// untap convoke or a chain of two (game.CastTapPaymentOptionsForEffect).

// castMovesTapping re-runs castMovesPayingOptional with the convoke or
// improvise payment, when one makes the cast affordable.
func (e *enumerator) castMovesTapping(card game.Card, from string, perm *game.CastPermission, offer *game.AlternativeCost, flashIf *game.FlashIf, chosen []int, giftTo, altOpponent uuid.UUID, branch *int, extra int, handExile, tapAny []uuid.UUID) {
	if e.castTaps != nil || offer != nil || len(handExile) > 0 || len(tapAny) > 0 || extra >= 0 {
		return
	}
	if game.AdditionalCostFor(game.CatalogKey(card)) != nil {
		return
	}
	announce := game.CastSpellParams{FromZone: from, OptionalCosts: chosen, CostBranch: branch, Face: card.ActiveFace}
	_, options := e.g.CastTapPaymentOptionsForEffect(e.seat, card, announce)
	if len(options) == 0 {
		return
	}
	price, err := e.g.PriceCastForEffect(e.seat, card, announce)
	if err != nil || price.Base.XSlots > 0 {
		return
	}
	reserved := optionalLife(e.g.OptionalCostsForCastLocked(e.seat, card), chosen) + e.g.CommanderTaxLifeForEffect(e.seat, card, from)
	taps, ok := e.castTapPayment(card, announce, options, reserved)
	if !ok {
		return
	}
	e.castTaps = taps
	defer func() { e.castTaps = nil }()
	e.castMovesPayingOptional(card, from, perm, offer, flashIf, chosen, giftTo, altOpponent, branch, extra, handExile, tapAny)
}

// castTapPayment walks the payment order and keeps each permanent whose
// tap lowers what the cast still owes, until the seat can pay the rest,
// the engine's tap budget is spent (game.CastTapBudgetForEffect, the
// number CastSpell holds TapIDs to) or the order runs out. A permanent
// that would pay nothing (a green creature once only {R} is left, under
// convoke's colour clause) is passed over, so the payment never taps a
// creature for nothing. False when no payment within the budget pays.
//
// Mana and taps first. When no payment is enough that way, the fewest
// taps with which 2 life for each of some Phyrexian symbols (CR 107.4f)
// pays the rest (#9407): Dismember off one artifact and 4 life.
// castPayment, which the move's own price search runs, picks how many.
// `reserved` is the life the cast owes besides.
func (e *enumerator) castTapPayment(card game.Card, announce game.CastSpellParams, options []uuid.UUID, reserved int) ([]uuid.UUID, bool) {
	budget, ok := e.g.CastTapBudgetForEffect(e.seat, card, announce)
	if !ok || budget <= 0 {
		return nil, false
	}
	ordered, _ := e.waterbendOrder(options)
	spend := e.g.WithSpellNumberForEffect(game.ManaSpendForCastParams(card, announce).PaidBy(e.seat))
	price, err := e.g.PriceCastForEffect(e.seat, card, announce)
	if err != nil {
		return nil, false
	}
	owed := price.Total.ManaValue()
	var taps []uuid.UUID
	var costs []game.ParsedCost // costs[i] is what the first i+1 taps leave
	for _, id := range ordered {
		if len(taps) >= budget || owed == 0 {
			break
		}
		with := announce
		with.TapIDs = append(append([]uuid.UUID(nil), taps...), id)
		price, err := e.g.PriceCastForEffect(e.seat, card, with)
		if err != nil {
			return nil, false
		}
		if left := price.Total.ManaValue(); left < owed {
			taps, owed = with.TapIDs, left
			costs = append(costs, price.Total)
			if e.canPayExcluding(price.Total, 0, spend, game.WithAutoTapExclusions(nil, taps)) {
				return taps, true
			}
		}
	}
	defer func() { e.castTaps = nil }()
	for i, cost := range costs {
		e.castTaps = taps[:i+1]
		if _, ok := e.castPayment(cost, spend, 0, noXCeiling, reserved, true); ok {
			return taps[:i+1], true
		}
	}
	return nil, false
}

// afterCastTaps is `priced` less what the cast's convoke or improvise
// payment pays: the identity outside castMovesTapping.
func (e *enumerator) afterCastTaps(card game.Card, from string, priced game.ParsedCost) game.ParsedCost {
	if len(e.castTaps) == 0 {
		return priced
	}
	return e.g.CastCostAfterTapsForEffect(e.seat, card, priced, game.CastSpellParams{FromZone: from, Face: card.ActiveFace, TapIDs: e.castTaps})
}
