package game

import "github.com/google/uuid"

// autotap_keep_held.go — tap32 (#7815): #6834's Keep retry weighed for the
// held cards.
//
// When the ordinary plan taps a Keep source (#6690: a utility land or
// rock, a mana creature), #6834 asks the costed planner for a plan that
// taps no Keep source, a Signet funded from plain sources, and took it
// whenever it funded the cost. It never asked what the swap did to the
// cards the player holds. For a lone {G} beside Llanowar Elves, Simic
// Signet and a Mountain, the retry funds the Signet from the Mountain:
// two permanents tapped for one mana, a {U} floated that empties at the
// end of the step, and a held {1}{U} left with only the Elves. The Elves
// alone pay the {G} and leave the Signet and the Mountain to cast it.
//
// Everywhere else held cards rank above Keep sources (heldScore.better:
// payable first, then keep), so the retry now keeps the ordinary plan
// when its costed plan leaves fewer held cards payable. When it leaves
// as many, the retry is taken as before.
//
// tap42 (#8092): "as many" is every count heldScore.better ranks above
// keep, not payable alone. Four Islands, Prismatic Lens and Treasure
// Vault pay a {2}{U} with Counterspell and a {U} card held: the climb
// picked an Island, the Lens and the Vault's {C}, which leaves three
// Islands and both cards castable together, and the retry then tapped
// two Islands and the Lens to keep the Vault, which leaves each castable
// but not both. The retry is now refused when it leaves fewer payable,
// or as many payable and fewer castable together (with the step's
// floating mana too, #7905). ORDERING ONLY: either plan pays
// the same cost from the same candidates, and the caller carries it out
// on a clone first (planFundsLocked). The affordability probe skips it.

// keepRetryKeepsHeldLocked reports whether the Keep retry's costed plan
// `cplan` leaves `p`'s held cards as well placed as the ordinary plan
// `plan` it would replace, on every count ranked above keep.
//
// Caller must hold g.mu.
func (g *Game) keepRetryKeepsHeldLocked(p *Player, plan, cplan tapPlan, excluded map[uuid.UUID]bool, wish *autoTapWish) bool {
	held := heldCardsFor(g, p.ID, wish.paidCard())
	if len(held) == 0 {
		return true
	}
	costed := netPositiveCosted(gatherSources(g, p.ID, excluded, wish.withoutRestricted(), true))
	all := append(append([]tapSource(nil), gatherWishedSources(g, p.ID, excluded, wish)...), costed...)
	j := &heldJudge{g: g, wish: wish, controller: p.ID, held: held, lands: landDropColors(g, p.ID), base: excluded,
		sources: heldSourceMemo(g, wish)}
	before, _ := j.judge(plan, all)
	after, _ := j.judge(cplan, all)
	return !before.heldAboveKeep(after)
}

// heldAboveKeep reports whether `a` beats `b` on a count heldScore.better
// ranks above keep: held cards payable, castable together, and both with
// the step's floating mana.
func (a heldScore) heldAboveKeep(b heldScore) bool {
	for _, d := range [][2]int{{a.payable, b.payable}, {a.together, b.together}, {a.floatPayable, b.floatPayable}, {a.floatTogether, b.floatTogether}} {
		if d[0] != d[1] {
			return d[0] > d[1]
		}
	}
	return false
}
