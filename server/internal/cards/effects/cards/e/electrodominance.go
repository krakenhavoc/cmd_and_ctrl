package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Electrodominance — Instant {X}{R}{R} (Tarkir: Dragonstorm Commander):
//
//	"Electrodominance deals X damage to any target. You may cast a spell
//	 with mana value X or less from your hand without paying its mana
//	 cost."
//
// Blaze's damage, then Kari Zev's Expertise's free cast with the ceiling
// at the announced X: a choose_cards pick over the hand (floor zero, "you
// may"), then the pass-closed free cast opened inside the resolution
// (offerFreeHandCast), ignoring timing (CR 608.2g), with an {X} spell cast
// at X = 0. The damage is dealt first and the target does not die until the
// resolution ends, so a spell cast now sees it still on the battlefield. A
// target that is illegal on resolution makes the whole spell do nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4a59d86e-405d-4c70-b2a5-c64f5cecfd9e",
		Name:         "Electrodominance",
		Purpose:      game.Purpose{Answers: game.AnswerRemove, Targets: game.ForTargets(game.TargetPurpose{Slot: 0, DamageIsX: true})},
		XMatters:     true,
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetAny(),
		OnResolve: effects.ResolveSteps(
			effects.Instruction(func(ctx *effects.Context) error { return effects.CmdrB19DealXToTheTarget(ctx) }),
			effects.Instruction(func(ctx *effects.Context) error {
				effects.OfferFreeHandCast(ctx, ctx.Controller(), electrodominanceFreeCast,
					"a spell with mana value X or less", effects.SpellWithManaValueAtMost(ctx.X()))
				return nil
			}),
		),
	})
}

// electrodominanceFreeCast is the offer's keyed continuation (#4246).
var electrodominanceFreeCast = effects.RegisterFreeHandCastOffer("choose-cards/electrodominance-cast", "Electrodominance")
