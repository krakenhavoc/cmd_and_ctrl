package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Deekah, Fractal Theorist — Legendary Creature — Human Wizard {4}{U},
// 3/3 (Secrets of Strixhaven Commander, #4834):
//
//	"Magecraft — Whenever you cast or copy an instant or sorcery spell,
//	 create a 0/0 green and blue Fractal creature token. Put X +1/+1
//	 counters on it, where X is that spell's mana value.
//	 {3}{U}: Target creature token can't be blocked this turn."
//
// The magecraft trigger fires once per cast and once per copy
// (Magecraft). X is read as the trigger resolves: the spell on the stack
// with its announced X (CR 202.3e), or the spell as it last existed on
// the stack when it was countered in response (CR 608.2h,
// socB4TriggeringSpellManaValue).
//
// The token is created first and the counters are then PUT on it, as
// printed, rather than entering with them
// (effects.CreateTokenThenPutPlusOneCounters): the counters ride the
// creation's keyed continuation, so a creation that waits on a question
// (a CR 616 order) still gets them, and a doubled creation puts X on
// each Fractal. With X = 0 the Fractal is a 0/0 and dies to CR 704.5f,
// as in paper. The step declares a footprint, so the trigger-order
// check can read it beside other cast triggers (#8673).
//
// No simplification.
const DeekahFractalTheoristOracleID = "6b071146-2f83-4fda-a55a-46fcb74e6f28"

// "deekah-fractal-theorist/before-fractal" was the step record that
// carried the event cursor and X across a pause when the magecraft was
// two closures (before #8673). Retired: an on-disk key, never reused.

func init() {
	effects.Register(effects.Spec{
		OracleID:     DeekahFractalTheoristOracleID,
		Name:         "Deekah, Fractal Theorist",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Magecraft("Deekah, Fractal Theorist — create a Fractal with X +1/+1 counters (magecraft)",
				effects.Do(effects.CreateTokenThenPutPlusOneCounters{
					Template:              effects.TokenCard("0/0 green and blue Fractal"),
					FromTriggeringSpellMV: true,
				})),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}{U}: Target creature token can't be blocked this turn",
			Purpose: effects.WithAnswers(effects.ForTargets(effects.CantBeBlockedUntilEOT(0, 0, 0)), game.AnswerCombatGrant),
			Cost:    effects.ManaCost("{3}{U}"),
			Targets: effects.TargetCreature("target creature token", effects.IsTokenPredicate()),
			Effect:  effects.TargetCantBeBlockedThisTurn("Deekah, Fractal Theorist"),
		}},
	})
}
