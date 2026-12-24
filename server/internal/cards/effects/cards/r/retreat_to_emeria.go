package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Retreat to Emeria — Enchantment {3}{W} (Battle for Zendikar, S82 gap batch
// c012, #5547):
//
//	"Landfall — Whenever a land you control enters, choose one —
//	 • Create a 1/1 white Kor Ally creature token.
//	 • Creatures you control get +1/+1 until end of turn."
//
// Felidar Retreat's landfall with a mode choice (the mode is chosen as the
// trigger goes on the stack, CR 603.3c). The pump affects the creatures you
// control as the mode resolves, locked then (CR 611.2c).
//
// No simplification.
func init() {
	// Declared as the first bullet's token, as Felidar Retreat's is (#6765).
	landfall := effects.LandfallPaying("Retreat to Emeria — choose one", game.LandfallPayoff{Tokens: 1}, func(*game.Game, *game.StackItem) error { return nil })
	landfall.Modes = effects.ChooseOne(
		effects.ModeDoing("Create a 1/1 white Kor Ally creature token.", nil,
			func(_ *game.StackItem, ctx *effects.Context, _ int) error {
				return effects.CreateToken{Template: effects.TokenCard("1/1 white Kor Ally"), N: 1}.Apply(ctx)
			}),
		effects.ModeDoing("Creatures you control get +1/+1 until end of turn.", nil,
			func(_ *game.StackItem, ctx *effects.Context, _ int) error {
				return effects.BoostUntilEOT{Match: effects.And(effects.Creature(), effects.YouControl()), Power: 1, Toughness: 1, Label: "Retreat to Emeria — +1/+1"}.Apply(ctx)
			}),
	)
	effects.Register(effects.Spec{
		OracleID:     "cc0cda37-9fea-48c6-897a-45f6b84e1eae",
		Name:         "Retreat to Emeria",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{landfall},
	})
}
