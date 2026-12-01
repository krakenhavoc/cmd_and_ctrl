package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Omen Machine — Artifact {6} (New Phyrexia, S82, #5575):
//
//	"Players can't draw cards.
//	 At the beginning of each player's draw step, that player exiles the top
//	 card of their library. If it's a land card, the player puts it onto the
//	 battlefield. Otherwise, the player casts it without paying its mana cost
//	 if able."
//
// The first line is Maralen of the Mornsong's draw limit at zero (CR 121.2b).
// The trigger is that player's: they exile, put the land, and cast. The cast
// is LandOntoBattlefieldOrMustCastFree's mandatory offer (CR 608.2g): no
// decline while a legal cast exists; a card that can't be cast stays exiled.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "dbf05c40-7274-4aaa-94d7-1f28cbe15e09",
		Name:         "Omen Machine",
		Completeness: effects.CompletenessFull,
		DrawLimits:   effects.PlayersCantDrawCards(),
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBeginDrawStep, effects.AnyPlayer, "Omen Machine — that player exiles the top card of their library; a land enters, anything else is cast if able",
				func(g *game.Game, item *game.StackItem) error {
					if item.Trigger == nil {
						return nil
					}
					player := item.Trigger.Event.Actor
					if p := g.PlayerByIDForEffect(player); p == nil || p.Eliminated {
						return nil
					}
					return g.ExileTopKeyedForEffect(player, player, 1,
						game.KeyedTail{Ref: effects.ExiledTopThenLandOrMustCast, Player: player, Source: item.SourceCardID, Word: "Omen Machine"})
				}),
		},
	})
}
