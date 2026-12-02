package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Squealing Devil — Creature — Devil {1}{R}, 2/1 (Dissension, S82 gap batch d075,
// #5598):
//
//	"Fear (This creature can't be blocked except by artifact creatures and/or
//	 black creatures.)
//	 When this creature enters, you may pay {X}. If you do, target creature gets
//	 +X/+0 until end of turn.
//	 When this creature enters, sacrifice it unless {B} was spent to cast it."
//
// Fear is the engine's keyword. The first trigger is Flameblast Dragon's shape:
// the target is chosen as it goes on the stack (CR 603.3d), X as it resolves
// (CR 608.2d) through MayPayX, and a paid X gives +X/+0 to the target as long as
// it is still legal (CR 608.2b). The second is Plaxmanta's
// DisSacrificeUnlessSpent, which reads what paid for the spell this permanent was
// (CR 400.7d). They are separate triggers, ordered by the controller, so the
// Devil may pump something and then be sacrificed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "9a5b404c-b55f-47ad-8f5d-322a1ec6650f",
		Name:            "Squealing Devil",
		Completeness:    effects.CompletenessFull,
		ReadsManaSpent:  game.ReadsOwnPayment,
		WantsColors:     []string{"B"},
		PrintedKeywords: []string{"fear"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisEnters("Squealing Devil — you may pay {X}; if you do, target creature gets +X/+0 until end of turn",
				func(g *game.Game, item *game.StackItem) error {
					return effects.MayPayX{
						Cost:  "{X}",
						Label: "Squealing Devil",
						Buys:  "give the target creature +X/+0 until end of turn",
						Unit:  game.PayAmountPower,
						Then:  squealingDevilPaid,
					}.Apply(effects.NewContext(g, item))
				}), effects.TargetCreature("target creature")),
			effects.DisSacrificeUnlessSpent("Squealing Devil", "B"),
		},
	})
}

// squealingDevilPaid is the paid half, keyed: X rides the prompt.
var squealingDevilPaid = effects.PayUnlessBranches("pay-unless/gap5-d075-squealing-devil-pump",
	func(ctx *effects.Context, r game.PayUnlessAnswer) error {
		id, ok := effects.B16FirstLegalTargetCard(ctx)
		if !ok || r.Number <= 0 {
			return nil
		}
		return effects.BoostUntilEOT{Target: id, Power: r.Number, Label: "Squealing Devil — +X/+0 until end of turn"}.Apply(ctx)
	}, nil)
