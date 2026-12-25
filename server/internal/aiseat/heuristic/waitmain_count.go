package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// waitmain_count.go is #8067's Config.CountActivationsWaitForMain: a free
// activation whose count reads a creature subtype the bot controls waits
// for the main phase while the hand holds one of that subtype to cast.
//
// Krenko, Mob Boss's "{T}: Create X 1/1 Goblins, where X is the number of
// Goblins you control" (`tokens_per_controlled: goblin`) was activated in
// the bot's own upkeep 36 times in data83's 60 Standard games. In 7 of
// them the main phase then cast a Goblin from the hand (Goblin Boarders,
// Courageous Goblin, Fanatical Firebrand, Searslicer Goblin), which
// Krenko activated after it would have counted: a token short each time.
// #6700's ActivationsWaitForMain (waitmain.go) holds only an activation
// that costs mana. This one costs a tap, and Krenko stays tapped for the
// rest of the turn whenever it is activated. The same activation is still
// on offer in the main phase, and only the bot's own plays change what X
// is before then.
//
// The upkeep loses more: in the same games' paired run, 31 upkeep
// activations were followed by the main phase casting a Goblin the draw
// step had brought, which the upkeep could not see.
//
// So, in the bot's own upkeep or draw step (the window waitmain.go holds
// in), such an activation waits:
//
//   - in the upkeep while its library holds a card, since the draw step's
//     card is still to come; the draw step decides again with it in hand;
//   - when the hand holds a creature card of the subtype whose mana value
//     the bot's untapped mana, and a land drop it has in hand, pays.
//     Colour is not read.

// countWaitsForMain reports whether m is a free activation that counts a
// subtype and waits for the main phase (Config.CountActivationsWaitForMain).
func (p *Policy) countWaitsForMain(st *state, m legal.Move) bool {
	if !p.cfg.CountActivationsWaitForMain || !p.beforeMain(st) || m.Kind != legal.KindActivate || st.seat == nil {
		return false
	}
	ap := decode[activateParams](m.Params)
	src := st.bf[ap.SourceCardID]
	if src == nil || src.Controller != st.me {
		return false
	}
	row := activatedRow(src, ap.AbilityIndex)
	if row == nil || row.SorcerySpeed || row.Purpose == nil || row.Purpose.TokensPerControlled == "" {
		return false
	}
	if st.step == "upkeep" && st.seat.Library.Count > 0 {
		return true
	}
	return st.castableOfSubtype(row.Purpose.TokensPerControlled)
}

// castableOfSubtype reports whether the bot's hand holds a creature card
// of subtype sub whose mana value its untapped mana pays, with one more
// for a land in hand while it has a land drop left.
func (st *state) castableOfSubtype(sub string) bool {
	sub = strings.ToLower(sub)
	mana := st.myMana
	landLeft := st.seat.LandsPlayedThisTurn < st.seat.LandDropsPerTurn
	if landLeft {
		for i := range st.seat.Hand.Cards {
			if isLand(&st.seat.Hand.Cards[i]) {
				mana++
				break
			}
		}
	}
	for i := range st.seat.Hand.Cards {
		c := &st.seat.Hand.Cards[i]
		if isLand(c) || !isCreature(c) || !hasSubtypeWord(c, sub) {
			continue
		}
		if manaValue(c.ManaCost, 0) <= mana {
			return true
		}
	}
	return false
}
