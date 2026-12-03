package cardsbu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Cerise, Slayer of Fear — Legendary Creature — Human Cleric Knight
// {3}{W}{W}, 5/5 (Alchemy: Wilds of Eldraine, S82 GAP7 batch f112, #6479):
//
//	"First strike, lifelink
//	 At the beginning of your second main phase, if you gained life this
//	 turn, seek a card with the highest mana value among cards in your
//	 library with mana value less than or equal to the amount of life you
//	 gained this turn."
//
// The intervening if (CR 603.4) is read as the phase begins and as the
// ability resolves; the life gained is the turn's total for the controller.
// The seek (seek.go, seam S7-03) takes one card at random from those at the
// greatest mana value that does not exceed it.
//
// No simplification.
func init() {
	gained := func(g *game.Game, you uuid.UUID) bool { return effects.S82F112LifeGainedThisTurn(g, you) > 0 }
	effects.Register(effects.Spec{
		OracleID:        "8ae76292-daf2-4200-924f-58a92fa1ba29",
		Name:            "Cerise, Slayer of Fear",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"first strike", "lifelink"},
		Purpose:         game.Purpose{Tutors: 1},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventStepBegan, effects.AllOf(effects.StepBegan(game.StepPostcombatMain, true),
				func(_ game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
					return source != nil && gained(g, source.Controller)
				}),
				"Cerise, Slayer of Fear — seek the highest mana value card up to the life you gained this turn",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					n := effects.S82F112LifeGainedThisTurn(g, ctx.Controller())
					if n <= 0 {
						return nil
					}
					return effects.S82F112CerisePicksTheHighest(ctx, n)
				}),
		},
	})
}
