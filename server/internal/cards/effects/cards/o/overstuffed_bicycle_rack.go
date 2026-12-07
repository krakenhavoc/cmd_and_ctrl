package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Overstuffed Bicycle Rack — Plane — Amsterdam (Black Lotus Unknown
// Planechase, S82 seam S8-09, #6479):
//
//	"When you planeswalk here and at the beginning of each upkeep, you may
//	 draw a card. If you do, discard a card.
//	 Cards in each player's hand have cycling 2.
//	 Whenever chaos ensues, creatures you control get +X/+X until end of
//	 turn, where X is the number of cards you've drawn this turn."
//
// A plane (ADR 0216 §6). The loot is one trigger with two conditions; the
// discard happens only if the draw was taken. "Cycling 2" is cycling {2}
// (the Un-style cost of the printed Bicycle Rack): a hand-zone ability grant
// read from the command zone (CR 901.7) reaching every player's hand, each
// card cycled by its owner (CR 602.2). The chaos pump counts the planar
// controller's draws this turn as it resolves (CR 608.2h).
//
// No simplification.
func init() {
	const cycling = "overstuffed-bicycle-rack/cycling"
	effects.Register(effects.Spec{
		OracleID:     "0cb129d9-bd1e-42e7-820c-738a759cf6a3",
		Name:         "Overstuffed Bicycle Rack",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key:       cycling,
			Zone:      game.ZoneHand,
			Activated: []effects.ActivatedAbility{effects.Cycling("{2}")},
			Text:      "Cycling 2",
		}},
		Static: []game.StaticAbility{
			effects.Labelled(effects.GrantAbilitiesInZone(game.ZoneHand, effects.AnyCardInAnyZonePile, cycling),
				"Cards in each player's hand have cycling 2."),
		},
		Triggered: []game.TriggeredAbility{
			effects.WhenYouPlaneswalkToThisAndAtEachUpkeep("Overstuffed Bicycle Rack — you may draw a card. If you do, discard a card",
				effects.OldB223MayLoot("Overstuffed Bicycle Rack: draw a card, then discard a card?")),
			effects.WheneverChaosEnsues("Overstuffed Bicycle Rack — creatures you control get +X/+X until end of turn, where X is the number of cards you've drawn this turn",
				effects.CreaturesYouControlGetPlusXForEachCardYouDrewThisTurn("Overstuffed Bicycle Rack — +X/+X until end of turn")),
		},
	})
}
