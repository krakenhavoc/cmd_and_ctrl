package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d053_helpers.go — shared by the Onslaught gap batch d053 (#5610).

// OldD053CountOnBattlefield is "the number of <subtype>s on the battlefield":
// every permanent of any player with the creature type, read through the
// layered view (a changeling counts, CR 702.73a).
func OldD053CountOnBattlefield(g *game.Game, subtype string) int {
	n := 0
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.HasSubtype(subtype) {
			n++
		}
	}
	return n
}
