package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Bicycle Rack — Plane — Amsterdam (Black Lotus Unknown Planechase, S82 seam S8-09,
// #6479):
//
//	"Cards in each player's hand have cycling {2}.
//	 Chaos: Until end of turn, creatures you control have "This creature gets
//	 +1/+1 for each card you've discarded this turn.""
//
// A plane (ADR 0216 §6). The static is a hand-zone ability grant read from
// the command zone (CR 901.7, ADR 0093 amendment 2026-10-13) that reaches
// every card in every player's hand, not only the planar controller's: the
// cycling row (CR 702.29a) is the card's, so its owner activates it
// (CR 602.2), and a card that already prints cycling has both. The chaos
// ability gives the creatures the planar controller controls as it resolves
// (CR 611.2c) a granted static until end of turn whose "you" is the
// creature's controller; the count is that player's discards this turn
// (cycling discards count, CR 702.29a), read live.
//
// No simplification.
func init() {
	const cycling, pump = "bicycle-rack/cycling", "bicycle-rack/discard-pump"
	effects.Register(effects.Spec{
		OracleID:     "9580cf0a-0c0d-4e78-a6cc-bb14c5cc5d23",
		Name:         "Bicycle Rack",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{
			{
				Key:       cycling,
				Zone:      game.ZoneHand,
				Activated: []effects.ActivatedAbility{effects.Cycling("{2}")},
				Text:      "Cycling {2}",
			},
			{
				Key:    pump,
				Static: []game.StaticAbility{effects.ThisGetsPlusOneForEachCardYouDiscardedThisTurn()},
				Text:   "This creature gets +1/+1 for each card you've discarded this turn.",
			},
		},
		Static: []game.StaticAbility{
			effects.Labelled(effects.GrantAbilitiesInZone(game.ZoneHand, effects.AnyCardInAnyZonePile, cycling),
				"Cards in each player's hand have cycling {2}."),
		},
		Triggered: []game.TriggeredAbility{
			effects.WheneverChaosEnsues("Bicycle Rack — creatures you control gain \"This creature gets +1/+1 for each card you've discarded this turn\"",
				func(g *game.Game, item *game.StackItem) error {
					return effects.GrantAbilitiesFor{
						Match: effects.And(effects.Creature(), effects.YouControl()),
						Keys:  []string{pump},
						Label: "Bicycle Rack — until end of turn, creatures you control have \"This creature gets +1/+1 for each card you've discarded this turn.\"",
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}
