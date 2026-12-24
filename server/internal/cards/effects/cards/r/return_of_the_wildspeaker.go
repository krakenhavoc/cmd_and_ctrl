package cardsr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Return of the Wildspeaker — Instant {4}{G} (EDHREC rank 178):
//
//	"Choose one —
//	 • Draw cards equal to the greatest power among non-Human
//	   creatures you control.
//	 • Non-Human creatures you control get +3/+3 until end of turn."
//
// Green's instant-speed choice between a refill and an alpha strike.
// The roadmap filed it under "until end of turn" as a blocked card;
// #314 shipped the turn-scoped statics and it is now two primitives
// on two modes:
//
//   - The draw reads CurrentPower — effective power plus counters —
//     so a creature pumped earlier in the turn, or carrying +1/+1
//     counters, draws the bigger number, as printed.
//   - The pump is BoostUntilEOT with a Match predicate, snapshotted
//     at resolution (CR 611.2c): a creature that enters after the
//     spell resolves is not pumped, and a creature that becomes
//     Human afterwards keeps the bonus.
//
// "Non-Human" reads the post-layer subtype list, so a type-changing
// effect composes.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2b76f9e9-cd28-4eaf-8674-215c34263f96",
		Name:         "Return of the Wildspeaker",
		Completeness: effects.CompletenessFull,
		Modes: effects.ChooseOne(
			// #4734: a draw answers nothing.
			effects.ModeWithPurpose(effects.Mode("Draw cards equal to the greatest power among non-Human creatures you control."),
				game.Purpose{Answers: game.AnswerValue, DrawsCounted: game.DrawCountGreatestPowerNonHuman, CountsFightCreatures: true}), // #6593
			// #4734: +3/+3 is a pump. #7155: to the team, Humans left out.
			effects.ModeWithPurpose(effects.Mode("Non-Human creatures you control get +3/+3 until end of turn."),
				game.Purpose{Answers: game.AnswerPump, TeamPump: &game.Pump{Power: 3, Toughness: 3}, TeamPumpExceptSubtype: "Human"}),
		),
		OnResolve: effects.ResolveSteps(
			// The second bullet waits for a prompt the first one's draw asks (CR 608.2c, #4155).
			effects.Instruction(func(ctx *effects.Context) error {
				if !ctx.HasMode(0) {
					return nil
				}
				best := 0
				reader := ctx.TextReader()
				for _, c := range ctx.Game.BattlefieldCardsForEffect() {
					if !nonHumanCreatureYouControl(ctx.Game, ctx.Controller(), game.ThroughTextOf(reader, c)) {
						continue
					}
					if p := c.CurrentPower(); p > best {
						best = p
					}
				}
				return effects.DrawCards{Player: ctx.Controller(), N: best}.Apply(ctx)
			}),
			effects.Instruction(func(ctx *effects.Context) error {
				if !ctx.HasMode(1) {
					return nil
				}
				return effects.BoostUntilEOT{
					Match:     nonHumanCreatureYouControl,
					Power:     3,
					Toughness: 3,
					Label:     "Return of the Wildspeaker — non-Human creatures you control get +3/+3",
				}.Apply(ctx)
			}),
		),
	})
}

// nonHumanCreatureYouControl is the clause both modes share. "Human" is
// a word of the spell's text (CR 612.2, #3984), read through the lens
// each walk lends: mode 0's loop and BoostUntilEOT's snapshot.
func nonHumanCreatureYouControl(_ *game.Game, caster uuid.UUID, c game.Card) bool {
	return c.IsCreature() && c.Controller == caster && !c.HasSubtypeWord("Human")
}
