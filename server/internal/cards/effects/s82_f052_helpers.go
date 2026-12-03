package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// DevotionToHybrid is "your devotion to hybrid" (Blended Twistling, S82 gap
// batch f052, #6479): the number of hybrid mana symbols in the mana costs of the
// permanents `controller` controls (CR 107.4e). A symbol is hybrid when it can
// be paid with either of two colors ({G/W}) or with a color or two generic mana
// ({2/W}); a plain Phyrexian symbol ({G/P}) is not. A face-down permanent has
// no mana cost to count (CR 708.2a).
func DevotionToHybrid(g *game.Game, controller uuid.UUID) int {
	n := 0
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller != controller || c.FaceDownIsPermanent() {
			continue
		}
		cost, err := game.ParseCost(c.ManaCost)
		if err != nil {
			continue
		}
		for _, req := range cost.Required {
			if len(req.Options) >= 2 || req.HasNumericAlt {
				n++
			}
		}
	}
	return n
}
