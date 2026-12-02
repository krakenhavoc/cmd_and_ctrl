package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Devastating Dreams — Sorcery {R}{R} (Torment, #5612):
//
//	"As an additional cost to cast this spell, discard X cards at random.
//	 Each player sacrifices X lands of their choice. Devastating Dreams
//	 deals X damage to each creature."
//
// X is announced as the spell is cast (CR 107.3a, 601.2b) and the engine
// draws that many cards at random from the rest of the caster's hand as
// the cost is paid (DiscardXAtRandomCost; CR 701.9b, 601.2h); a hand with
// fewer cards can't pay it (CR 118.3). On resolution Wildfire's shape
// with X for four: every living player, in APNAP order, chooses X lands
// (all of them when they control fewer), the choices are sacrificed
// together, and only then does every creature take X damage, the spell
// being the source (CR 608.2c). X = 0 discards, sacrifices and deals
// nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "18994c4c-9b5d-4b58-a5c3-646fbc92f9c7",
		Name:           "Devastating Dreams",
		Completeness:   effects.CompletenessFull,
		XMatters:       true,
		AdditionalCost: effects.DiscardXAtRandomCost(),
		Purpose:        game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, AmountIsX: true}},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			x := ctx.X()
			if x <= 0 {
				return nil
			}
			return ctx.PlayersSacrificeThen(effects.S82OldB475SeatsOwing(ctx.Game, x),
				effects.SacrificeSpec("a land", effects.Land()), "Devastating Dreams — sacrifice X lands",
				devastatingDreamsDamage, ctx.RunData(nil))
		},
	})
}

// devastatingDreamsDamage is "deals X damage to each creature", run once
// the lands have left. An on-disk key: never renamed, never reused.
var devastatingDreamsDamage = effects.RunThen("prompt-run/devastating-dreams-damage", func(ctx *effects.Context, _ game.RunDone) error {
	return effects.DamageEachMatching(ctx, effects.Creature(), ctx.X())
})
