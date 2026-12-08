package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Gunky Runner — Legendary Creature — Slug Gamer {5}{B}, 5/5 (Unknown
// Event playtest):
//
//	"Ew-minance — When The Gunky Runner enters and at the beginning of the
//	 first upkeep in a game where it's your commander, shuffle three Gunk
//	 cards into each opponent's library. (Gunk is a colorless sorcery card
//	 with no mana cost and cycling {4}.)
//	 Whenever an opponent loses life, they shuffle that many Gunk cards into
//	 their library.
//	 Ready to run (You can have two commanders if both have ready to run.)"
//
// S82 seam S8-36 (#6479, Q18 (a)): Gunk is the card its reminder text
// defines, the same token card Gunk Slug makes (DefineGunk): made from
// nothing and owned by the player whose library it is shuffled into. The
// first trigger is The Highland Runner's two conditions
// (EntersOrFirstUpkeepAsYourCommander). "That many" is the life the
// opponent lost in the one event. "Ready to run" is a deck-building pairing
// the deck checker reads off the oracle text.
//
// No simplification.
func init() {
	const oracle = "7d3b14c9-0a0a-479b-a7fe-a87ec708e74d"
	effects.DefineGunk(oracle)
	ew := effects.OnAny([]game.EventKind{game.EventETB, game.EventBeginUpkeep}, effects.EntersOrFirstUpkeepAsYourCommander,
		"Ew-minance — The Gunky Runner — shuffle three Gunk cards into each opponent's library",
		func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			for _, opp := range ctx.Opponents() {
				if err := effects.ShuffleGunkInto(ctx, opp, 3); err != nil {
					return err
				}
			}
			return nil
		})
	ew.Zones = []game.ZoneKind{game.ZoneBattlefield, game.ZoneCommand}
	effects.Register(effects.Spec{
		OracleID:     oracle,
		Name:         "The Gunky Runner",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			ew,
			{
				Watches: []game.EventKind{game.EventChangeLife, game.EventDealDamage},
				AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
					_, ok := effects.B04OpponentLostLife(ev, source.Controller, g)
					return ok
				},
				Key: "The Gunky Runner — that player shuffles that many Gunk cards into their library",
				Effect: func(g *game.Game, item *game.StackItem) error {
					lost, ok := effects.B04OpponentLostLife(item.Trigger.Event, item.Controller, g)
					if !ok {
						return nil
					}
					return effects.ShuffleGunkInto(effects.NewContext(g, item), item.Trigger.Event.Target, lost)
				},
			},
		},
	})
}
