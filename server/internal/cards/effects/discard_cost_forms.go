package effects

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// discard_cost_forms.go — the S82 seam discard-cost-forms (#5458): a
// spell's additional or optional cost that discards at random, discards
// the whole hand, or (on a kicker) discards a creature card, and the
// count read off the discarded card (game/engine_cast_discards.go).

// DiscardAtRandomCost is "As an additional cost to cast this spell,
// discard a card at random" (Sonic Burst): the engine draws the card as
// the cast is paid, after every other cost (CR 701.9b, 601.2h). A hand
// with no other card can't pay it (CR 118.3).
func DiscardAtRandomCost() *game.AdditionalCost {
	return &game.AdditionalCost{DiscardCards: 1, DiscardAtRandom: true, Label: "Discard a card at random"}
}

// DiscardXAtRandomCost is "As an additional cost to cast this spell,
// discard X cards at random" (Devastating Dreams, S82): X is announced
// (CR 107.3a, 601.2b) and the engine draws that many cards from the rest
// of the hand as the cast is paid (CR 701.9b, 601.2h). A hand with fewer
// cards can't pay it (CR 118.3); X = 0 discards nothing. The spell reads
// X with ctx.X().
func DiscardXAtRandomCost() *game.AdditionalCost {
	return &game.AdditionalCost{DiscardX: true, DiscardAtRandom: true, Label: "Discard X cards at random"}
}

// BuybackPayLifeDiscardAtRandom is "Buyback—Pay N life, Discard a card at
// random" (Flowstone Flood): the buyback (CR 702.27a) is paid with the
// life (CR 119.4) and a random discard drawn by the engine.
func BuybackPayLifeDiscardAtRandom(life int) game.AdditionalCost {
	return game.AdditionalCost{
		Optional:        true,
		Key:             game.BuybackKey,
		PayLife:         life,
		DiscardCards:    1,
		DiscardAtRandom: true,
		Label:           fmt.Sprintf("Buyback—Pay %d life, Discard a card at random", life),
	}
}

// SacrificeAllPermanentsAndDiscardYourHand is "As an additional cost to
// cast this spell, sacrifice all permanents you control and discard your
// hand" (Kaervek's Spite): SacrificeAllCost over every permanent, and the
// whole hand named by the engine. Nothing is chosen, and an empty board
// and an empty hand pay it (CR 118.3).
func SacrificeAllPermanentsAndDiscardYourHand() *game.AdditionalCost {
	c := SacrificeAllCost("permanents you control")
	c.DiscardHand = true
	c.Label = "Sacrifice all permanents you control and discard your hand"
	return c
}

// KickerDiscardACreatureCard is "Kicker—{mana}, Discard a creature card"
// (Dralnu's Pet, CR 702.33a): the caster names the creature card on
// discard_ids. Read the discarded card's mana value at entry with
// CastCounts.DiscardedManaValue.
func KickerDiscardACreatureCard(mana string) game.AdditionalCost {
	return game.AdditionalCost{
		Optional:        true,
		Key:             game.KickerKey,
		ManaCost:        mana,
		DiscardCards:    1,
		DiscardCreature: true,
		Label:           "Kicker—" + mana + ", Discard a creature card",
	}
}

// checkDiscardCostForms is Register's guard for the random and whole-hand
// discards on a cast: each where the engine names its cards.
func checkDiscardCostForms(spec Spec) {
	check := func(where string, c *game.AdditionalCost, mandatory bool) {
		if c == nil {
			return
		}
		switch {
		case c.DiscardAtRandom && c.DiscardX && (!mandatory || c.DiscardCards != 0 || c.DiscardFiltered() || c.DiscardHand):
			panic(fmt.Sprintf("effects.Register: %q %s discards X cards at random outside the mandatory slot or beside a count — build it with DiscardXAtRandomCost", spec.Name, where))
		case c.DiscardAtRandom && !c.DiscardX && (c.DiscardCards < 1 || c.DiscardFiltered() || c.DiscardHand):
			panic(fmt.Sprintf("effects.Register: %q %s discards at random but not a fixed number of any cards — build it with DiscardAtRandomCost", spec.Name, where))
		case c.DiscardHand && (!mandatory || c.DiscardCards != 0 || c.DiscardFiltered() || c.DiscardX):
			panic(fmt.Sprintf("effects.Register: %q %s discards your hand outside the mandatory slot or beside a count — build it with SacrificeAllPermanentsAndDiscardYourHand", spec.Name, where))
		case (c.DiscardHand || c.DiscardAtRandom) && c.ExileFromHand != nil:
			panic(fmt.Sprintf("effects.Register: %q %s discards cards the engine names beside a hand exile", spec.Name, where))
		}
	}
	hand := spec.AdditionalCost != nil && spec.AdditionalCost.DiscardHand
	check("additional cost", spec.AdditionalCost, true)
	if ac := spec.AdditionalCost; ac != nil {
		for i := range ac.Either {
			if ac.Either[i].DiscardAtRandom || ac.Either[i].DiscardHand {
				panic(fmt.Sprintf("effects.Register: %q either/or branch %d discards cards the engine names — no printed branch does", spec.Name, i))
			}
		}
	}
	for i := range spec.OptionalCosts {
		oc := &spec.OptionalCosts[i]
		check(fmt.Sprintf("optional cost %q", oc.Key), oc, false)
		if hand && oc.DiscardAtRandom {
			panic(fmt.Sprintf("effects.Register: %q discards its hand and, optionally, at random — no printed card does", spec.Name))
		}
		if oc.DiscardAtRandom && oc.MaxPayments() > 1 {
			panic(fmt.Sprintf("effects.Register: %q optional cost %q discards at random and repeats", spec.Name, oc.Key))
		}
	}
}
