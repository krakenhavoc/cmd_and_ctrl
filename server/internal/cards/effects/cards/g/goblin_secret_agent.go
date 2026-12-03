package cardsg

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Goblin Secret Agent — Creature — Goblin Rogue {2}{R}, 2/2 (Unhinged, S82
// gap batch f050, #6479):
//
//	"First strike
//	 At the beginning of your upkeep, reveal a card from your hand at random."
//
// One card of the controller's hand, drawn from the game's keyed random
// stream (ADR 0054), is shown to the whole table (CR 701.20a); it does not
// move. An empty hand reveals nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "29dd5665-ebd9-4034-a8ad-962f12a63e6a",
		Name:            "Goblin Secret Agent",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"first strike"},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Goblin Secret Agent — reveal a card from your hand at random",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					p := g.PlayerByIDForEffect(ctx.Controller())
					if p == nil || p.Hand == nil {
						return nil
					}
					ids := make([]uuid.UUID, 0, len(p.Hand.Cards))
					for _, c := range p.Hand.Cards {
						ids = append(ids, c.InstanceID)
					}
					pick := g.ChooseAtRandomForEffect(effects.RandomDraw(ctx), ids, 1)
					g.RevealForEffect(game.RevealSpec{
						Player: p.ID,
						Source: ctx.Source(),
						Reason: "Goblin Secret Agent — reveal a card from your hand at random",
						Cards:  pick,
					})
					return nil
				}),
		},
	})
}
