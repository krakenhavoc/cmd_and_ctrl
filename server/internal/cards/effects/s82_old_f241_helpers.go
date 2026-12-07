package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f241_helpers.go — GAP7 batch f241 (#6479): "your highest commander
// tax among your commanders" (Tax Bolt, Tax Draw, Tax Hounds, Tax Keeper, Tax
// Sweeper).

// HighestCommanderTax is the largest commander tax among the commanders
// `player` owns, the amount they would pay now to cast one from the command
// zone: {2} for each previous time that commander was cast from the command
// zone this game (CR 903.8). Player.CommanderCasts is that per-commander
// count, and a card that stopped being a commander (or became one anew, with
// a count of zero) is read as the game says it is now. No commander: 0.
//
// Caller must hold the game lock (an effect, or a layer pass, does).
func HighestCommanderTax(g *game.Game, player uuid.UUID) int {
	p := g.PlayerByIDForEffect(player)
	if p == nil {
		return 0
	}
	best := 0
	for _, id := range g.OwnedCommandersForEffect(player) {
		if tax := 2 * p.CommanderCasts[id]; tax > best {
			best = tax
		}
	}
	return best
}

// BearForceVehicleToken is The Bear Force Pilot Runner's 0/0 colorless
// Vehicle artifact token with flying, "This creature gets +1/+1 for each Bear
// you control," and crew 2. The pump is a layer 7c self-modify re-read on
// every layer pass, counting the Bears its controller controls (CR 109.5).
func BearForceVehicleToken() game.Card { return TokenFromCatalog(printedBearForceVehicleToken) }

// printedBearForceVehicleToken is that Vehicle as PRINTED. Its slug is an
// on-disk identity and is never renamed.
func printedBearForceVehicleToken() TokenTemplate {
	return TokenTemplate{
		Slug: "vehicle-bear-force",
		Card: game.Card{
			Name:     "Vehicle",
			TypeLine: "Token Artifact — Vehicle",
			Keywords: []string{"flying"},
		},
		Static: []game.StaticAbility{{
			Label:     "This creature gets +1/+1 for each Bear you control.",
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7C_Modify,
			AppliesTo: SelfOnly,
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				bear := source.TextSubtype("Bear")
				n := CountPermanentsYouControl(g, source, func(c *game.Card) bool { return c.HasSubtype(bear) })
				c.Power += n
				c.Toughness += n
			},
		}},
		Activated: []game.ActivatedAbilityShape{crewTokenAbility("Vehicle", 2)},
		Text:      "Flying\nThis creature gets +1/+1 for each Bear you control.\nCrew 2",
	}
}
