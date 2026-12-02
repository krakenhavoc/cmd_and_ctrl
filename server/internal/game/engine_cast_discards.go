package game

import "github.com/google/uuid"

// engine_cast_discards.go — the S82 seam discard-cost-forms (#5458): a
// spell's additional or optional cost that discards cards the caster does
// not choose.
//
//   - "As an additional cost to cast this spell, discard a card at random"
//     (Sonic Burst; AdditionalCost.DiscardAtRandom). CR 701.9b: "Some
//     effects, however, require a random discard".
//   - "Buyback—Pay 3 life, Discard a card at random" (Flowstone Flood):
//     the same, on an optional cost.
//   - "sacrifice all permanents you control and discard your hand"
//     (Kaervek's Spite; AdditionalCost.DiscardHand).
//
// CR 601.2h: "First, they pay all costs that don't involve random
// elements or moving objects from the library to a public zone, in any
// order. Then they pay all remaining costs in any order." So the engine
// names these cards once the rest of the announcement is validated, from
// the hand without the spell and without any card another component of
// the cast spends, and the cards are discarded after the named ones. The
// names ride the announcement (CastSpellParams.engineDiscards), so a cast
// parked on a CR 903.9 question and made again discards the same cards
// rather than drawing again (ActivateAbilityParams.randomDiscards is the
// activation's twin).

// engineCastDiscardsLocked names the cards the plan's random and
// whole-hand discards take, in plan order. `taken` is every hand card
// another component of the cast spends. `preset` is a re-run's earlier
// answer: it is checked again (each card still in the pool, each once,
// the right number) rather than drawn again. ErrCantPayRandomDiscard when
// the hand is short of a random discard's count (CR 118.3). `x` is the
// announced X, the count of "discard X cards at random" (Devastating
// Dreams, S82).
//
// Caller must hold g.mu for writing (it draws from the game's RNG).
func (g *Game) engineCastDiscardsLocked(playerID, castID uuid.UUID, plan []costPayment, x int, taken, preset []uuid.UUID) ([]uuid.UUID, error) {
	random, hand := 0, false
	for _, pay := range plan {
		switch {
		case pay.cost.DiscardHand:
			hand = true
		case pay.cost.DiscardAtRandom:
			random += randomDiscardCount(pay.cost, x)
		}
	}
	if random == 0 && !hand {
		if len(preset) > 0 {
			return nil, ErrInvalidParam
		}
		return nil, nil
	}
	pool := g.RandomDiscardPoolForEffect(playerID, castID, taken)
	if hand {
		// The whole hand is discarded; a random discard beside it in the
		// same plan draws nothing more than the hand holds, and every card
		// goes either way. effects.Register keeps the two apart.
		if preset != nil && !engineDiscardsSameSet(preset, pool) {
			return nil, ErrInvalidParam
		}
		return pool, nil
	}
	return g.randomDiscardsLocked(playerID, castID, random, preset, taken)
}

// engineDiscardsSameSet reports whether two lists name the same cards, each once.
func engineDiscardsSameSet(a, b []uuid.UUID) bool {
	if len(a) != len(b) {
		return false
	}
	in := make(map[uuid.UUID]int, len(b))
	for _, id := range b {
		in[id]++
	}
	for _, id := range a {
		if in[id] == 0 {
			return false
		}
		in[id]--
	}
	return true
}

// randomDiscardCount is how many cards one payment of a random-discard
// cost draws: the printed count, or the announced X for "discard X cards
// at random" (Devastating Dreams, S82; a negative X reads as 0).
func randomDiscardCount(c AdditionalCost, x int) int {
	if !c.DiscardAtRandom {
		return 0
	}
	if c.DiscardX {
		return max(x, 0)
	}
	return c.DiscardCards
}

// RandomCastDiscardsPayableForEffect reports whether `playerID`'s hand
// holds enough cards, the spell `castID` and `alsoNamed` named discards
// aside, for the random discards of one announcement's plan (the
// mandatory cost, then each chosen optional one) at the announced X:
// CR 118.3 for the bot's enumerator, so it never offers a cast the engine
// refuses. True for a plan with no random discard. Caller holds g.mu.
func (g *Game) RandomCastDiscardsPayableForEffect(playerID, castID uuid.UUID, mandatory *AdditionalCost, optional []AdditionalCost, chosen []int, alsoNamed, x int) bool {
	random := 0
	for _, pay := range castCostPayments(mandatory, optional, chosen) {
		random += randomDiscardCount(pay.cost, x)
	}
	return random == 0 || len(g.RandomDiscardPoolForEffect(playerID, castID, nil)) >= random+alsoNamed
}
