package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// cmdrB5Dragon is the Dragon creature type, read through the effective
// subtype list so a changeling or a granted type counts.
func CmdrB5Dragon() CardPredicate { return OfCreatureType("Dragon") }

// CmdrB5CountBattlefield counts the battlefield permanents, of any
// controller, that pass pred, read through the layered view. `viewer` is
// the controller of the spell or ability that counts: at an Emperor table
// it sees only the permanents within its range of influence (CR 801.11,
// #9148, through CountSeenOnBattlefield). Every table without a limited
// range counts the whole battlefield, as printed.
func CmdrB5CountBattlefield(g *game.Game, viewer uuid.UUID, pred func(game.Card) bool) int {
	return CountSeenOnBattlefield(g, viewer, pred)
}

// cmdrB5CountYouControl counts the permanents `controller` controls that
// pass pred.
func CmdrB5CountYouControl(g *game.Game, controller uuid.UUID, pred func(game.Card) bool) int {
	return CmdrB5CountBattlefield(g, controller, func(c game.Card) bool {
		return c.Controller == controller && pred(c)
	})
}

// CmdrB5CountAllGraveyards counts the cards in every graveyard that pass
// pred. `viewer` is the controller of the counting spell or ability: at
// an Emperor table a graveyard of a player outside its range of influence
// is not seen (CR 801.11, #9148). A graveyard card has no controller, so
// it is placed with the player whose graveyard holds it (CR 801.2b).
func CmdrB5CountAllGraveyards(g *game.Game, viewer uuid.UUID, pred func(game.Card) bool) int {
	n := 0
	for _, p := range g.Seats {
		if p == nil || p.Graveyard == nil || (viewer != uuid.Nil && !g.WithinInfluenceLocked(viewer, p.ID)) {
			continue
		}
		for _, c := range p.Graveyard.Cards {
			if pred(c) {
				n++
			}
		}
	}
	return n
}

// cmdrB5DivideGreatestPower is "X damage divided as you choose, where X is
// the greatest power among creatures you control as you cast this spell"
// (Monstrous Onslaught): the amount is read as the targets are announced,
// so it is fixed for the cast (CR 601.2d, 601.2i).
var CmdrB5DivideGreatestPower = game.RegisterDivideAmount("greatest-power-you-control",
	func(g *game.Game, a game.DivideAmountArgs) game.DivideSpec {
		return game.DivideSpec{Total: B42GreatestPowerControlledBy(g, a.Controller)}
	})
