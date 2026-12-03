package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Master of Cuisine — Legendary Creature — Human Chef {R}{G}{W}, 3/3
// (Unknown Event, S82 gap7 batch f076, #6479):
//
//	"Whenever this creature attacks, create a Food token.
//	 Whenever you sacrifice a food, choose one —
//	 • Gelato — Target creature gains haste and trample until end of turn.
//	 • Pasta — Scry 1.
//	 • Pizza — Tap target creature."
//
// The sacrifice trigger is Experimental Confectioner's reader of a Food
// sacrificed under its controller (one trigger per Food, cost or effect), and
// a modal trigger (CR 603.3c): the mode, and then its target, are chosen as
// the trigger goes on the stack.
//
// No simplification.
func init() {
	sacrifice := effects.On(game.EventSacrifice, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		return effects.B31YouSacrificedAFood(ev, source, g)
	}, "The Master of Cuisine — choose one", func(*game.Game, *game.StackItem) error { return nil })
	sacrifice.Modes = effects.ChooseOne(
		effects.ModeDoing("Gelato — Target creature gains haste and trample until end of turn.",
			effects.TargetCreature("target creature"),
			func(item *game.StackItem, ctx *effects.Context, occ int) error {
				t, ok := effects.ModeTarget(ctx, occ)
				if !ok {
					return nil
				}
				return effects.GrantKeywordUntilEOT{Target: t.ID, Keywords: []string{"haste", "trample"}, Label: "The Master of Cuisine — Gelato"}.Apply(ctx)
			}),
		effects.ModeDoing("Pasta — Scry 1.", nil,
			func(item *game.StackItem, ctx *effects.Context, _ int) error {
				return effects.Scry{Player: item.Controller, N: 1}.Apply(ctx)
			}),
		effects.ModeDoing("Pizza — Tap target creature.",
			effects.TargetCreature("target creature"),
			effects.S82OldB485TapModeTargets),
	)
	// Pasta's scry is a fixed rider: declared on its bullet (ADR 0126 §6).
	sacrifice.Modes.Options[1].Purpose = game.Purpose{Scry: 1}
	effects.Register(effects.Spec{
		OracleID:     "af36a560-e573-457c-9f6d-857e8b2c0b51",
		Name:         "The Master of Cuisine",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisAttacks("The Master of Cuisine — create a Food token",
				effects.Do(effects.CreateToken{Template: effects.FoodToken(), N: 1})),
			sacrifice,
		},
	})
}
