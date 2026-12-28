package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// counter_wary_uncounterable.go is Config.CounterWarySkipsUncounterable
// (#9589): a cast that can't be countered is no key spell for ADR 0246's
// counter play-around.
//
// counterKeySpell took every costly cast as a key spell, so counterWary
// held a spell no counter can touch (CR 101.2: "can't" wins), or cast a
// bait before it. In bot272's seed 2720307, turn 10, wubrg-dragons passed
// both main phases with "hold Dragonlord Dromoka for a later turn" at a
// 65% risk, then cast Boros Signet as its bait; in seed 2720305, turn 7,
// izzet-spellslinger cast Rhystic Study as the bait before its commander,
// Niv-Mizzet, Parun. Both cards read cant_be_countered in the bot's own
// view (#9047), as Chalice's reader already uses (castCantBeCountered).
//
// With the switch on such a cast is not a key spell: it is not held, no
// bait goes before it, and it takes no place among #8459's waiting key
// spells. A "can't be countered" the view leaves out (Cavern of Souls'
// mana, Banefire's X) is not known before the cast and is not read.

// keyUncounterable reports whether cast cp of card can't be countered as
// the board stands, with the switch on.
func (st *state) keyUncounterable(card *protocol.CardView, cp castParams) bool {
	if !st.keySkipsUncounterable || card == nil {
		return false
	}
	if st.castSource(cp.InstanceID) == nil {
		return card.CantBeCountered
	}
	return st.castCantBeCountered(cp)
}
