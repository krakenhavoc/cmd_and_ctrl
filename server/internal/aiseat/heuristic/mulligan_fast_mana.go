package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// mulligan_fast_mana.go is Config.KeepCountsFastMana (#3615 bot28): a
// one-land hand that holds Sol Ring and a second mana source counts the
// rock as its second land when the mulligan costs a card.
//
// The land floor counted only lands, so one land, Sol Ring and Arcane
// Signet was "1 lands in 7" and went back whatever the hand size. That
// hand has four mana on turn two without drawing a land. In bot28's
// audit (seeds from 7555000, all-heuristic four-seat games) three such
// hands were mulliganed after the free mulligan, where keeping was
// seven cards, and each seat ended on six or five:
//
//   - 7557000 (mkc-deep-clue-sea): Forest, Sol Ring, Arcane Signet,
//     Ainok Survivalist, Mission Briefing, Esix, Thought Monitor. Kept
//     five.
//   - 7560000 (m3c-tricky-terrain): Forest, Sol Ring, Thought Vessel,
//     Magus of the Candelabra, Arcane Denial, Evacuation, Walking
//     Ballista. Kept six.
//   - 7556009 (lcc-veloci-ramp-tor): Rootbound Crag, Sol Ring, Arcane
//     Signet, Contest of Claws, Wayta, Tributary Instructor, Regal
//     Behemoth. Kept five.
//
// The free mulligan is untouched: a one-land seven still goes back for a
// fresh seven, as the judged positions want (judged-d9da91c1-6-s2's
// Forest and Llanowar Elves is shipped even at six, and stays shipped:
// an Elf makes one mana, not two).

// fastManaLand reports whether hand, holding manaLands lands that make
// mana alone, has a second land's worth of mana in its rocks: exactly
// one such land, a rock or dork of mana value at most one that nets two
// or more mana a turn (Sol Ring, Mana Crypt) the land casts, and another
// mana source (a rock, a dork or a land search) the land and that rock
// cast by turn two.
func fastManaLand(hand []protocol.CardView, manaLands int) bool {
	if manaLands != 1 {
		return false
	}
	var land *protocol.CardView
	for i := range hand {
		if isLand(&hand[i]) && makesManaAlone(&hand[i]) {
			land = &hand[i]
			break
		}
	}
	if land == nil {
		return false
	}
	big := -1
	for i := range hand {
		c := &hand[i]
		if isLand(c) || c.ManaCost == "" || manaValue(c.ManaCost, 0) > 1 || repeatableMana(c) < 2 {
			continue
		}
		if castableByLands([]protocol.CardView{*land, *c}, 1, true, false, false) {
			big = i
			break
		}
	}
	if big < 0 {
		return false
	}
	reach := 1 + repeatableMana(&hand[big])
	for i := range hand {
		c := &hand[i]
		if i == big || isLand(c) || c.ManaCost == "" || manaValue(c.ManaCost, 0) > reach {
			continue
		}
		if !repeatableManaSource(c) && (c.Purpose == nil || c.Purpose.Lands <= 0) && !landSearchRow(c) {
			continue
		}
		if castableByLands([]protocol.CardView{*land, *c}, reach, true, false, false) {
			return true
		}
	}
	return false
}
