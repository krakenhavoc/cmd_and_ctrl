package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// mulligan_mid_cast.go is Config.KeepMidNeedsCast (#9929): the free
// mulligan's cast check for the land counts between the floor
// (KeepNeedsCast, two lands) and the ceiling (KeepFloodNeedsCast, five).
// bot298's audit kept, on the free mulligan, four Forests beside Nested
// Shambler {B}, Plaguecrafter {2}{B} and Kodama of the East Tree (seed
// 298002, blc-squirreled-away), four Forests beside two five-drops and
// Ghalta (305003, mono-green-stompy), and Mountain, Plains and Spectator
// Seating beside two blue three-drops and two six-drops (298003,
// blc-family-matters). None cast a spell before turn three, and all three
// lost.

// castableByFour reports whether the hand's lands' colours cast a nonland
// spell in it at mana value keepFloodTurn or less: the ceiling's turn-four
// bar. A three-land hand counts on drawing its fourth land by then; the
// fourth land's colour is not known, so only generic mana stretches.
func (p *Policy) castableByFour(hand []protocol.CardView) bool {
	return castableByLands(hand, keepFloodTurn, p.cfg.KeepCountsManaLands, p.cfg.KeepCountsFilterLands, p.cfg.KeepReadsSplitHalves)
}
