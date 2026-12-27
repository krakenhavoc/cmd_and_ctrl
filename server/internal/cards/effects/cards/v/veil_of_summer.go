package cardsv

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Veil of Summer — Instant {G}:
//
//	"Draw a card if an opponent has cast a blue or black spell this
//	 turn. Spells you control can't be countered this turn. You and
//	 permanents you control gain hexproof from blue and from black until
//	 end of turn. (You and they can't be the targets of blue or black
//	 spells or abilities your opponents control.)"
//
// Three sentences, in printed order:
//
//   - THE DRAW reads the turn's casts (anOpponentCastASpellOfColorThisTurn):
//     any spell an opponent cast this turn that was blue or black as it
//     became cast (CR 601.2i), so an Adventure counts by its own colour
//     and one half of a split card by that half's (CR 709.3b, CR 715.3b),
//     whatever the card is now. A copy is not cast (CR 707.10) and never
//     counts.
//   - "SPELLS YOU CONTROL CAN'T BE COUNTERED THIS TURN" is a "this turn"
//     grant (ADR 0106 §4 decision 2, #1806), read at the counter gate,
//     so it covers spells already on the stack and spells cast later
//     this turn (CR 611.2c), and ends at cleanup (CR 514.2). "Control"
//     is the spell's current controller.
//   - THE HEXPROOF is two grants of "hexproof from [colour]" (CR 702.11e,
//     #3172, ADR 0038's amendment of 2026-10-13), one for blue and one
//     for black, each given twice over: to every permanent you control
//     as the spell resolves (GrantKeywordUntilEOT, CR 611.2c — a
//     permanent that arrives later this turn is not covered) and to you
//     (GainPlayerKeyword, until end of turn). An opponent's blue or
//     black spell or ability can no longer target either; a red or
//     colourless one still can, and your own spells always can.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "002965be-a36f-4a09-9ce0-c6535bca1703",
		Name:         "Veil of Summer",
		Purpose:      game.Purpose{Answers: game.AnswerProtect}, // #4734 slice 6
		Completeness: effects.CompletenessFull,
		OnResolve: effects.ResolveSteps(
			// The rest of the spell waits for a prompt the draw asks (CR 608.2c, #4155).
			effects.Instruction(func(ctx *effects.Context) error {
				blue, black := ctx.TextColor("U"), ctx.TextColor("B")
				if !anOpponentCastASpellOfColorThisTurn(ctx, blue, black) {
					return nil
				}
				return effects.DrawCards{N: 1}.Apply(ctx)
			}),
			effects.Instruction(func(ctx *effects.Context) error {
				blue, black := ctx.TextColor("U"), ctx.TextColor("B")
				if err := (effects.GrantCounterShield{From: "Veil of Summer", Grant: effects.SpellsCantBeCounteredThisTurn(
					"Spells you control can't be countered this turn.",
					game.CounterShieldYouControl, game.PermissionFilter{})}).Apply(ctx); err != nil {
					return err
				}
				hexproofFrom := []string{game.HexproofFromColor(blue), game.HexproofFromColor(black)}
				if err := (effects.GrantKeywordUntilEOT{
					Match:    effects.YouControl(),
					Keywords: hexproofFrom,
					Label:    "Veil of Summer — hexproof from blue and from black",
				}).Apply(ctx); err != nil {
					return err
				}
				for _, kw := range hexproofFrom {
					if err := (effects.GainPlayerKeyword{
						Player:  ctx.Controller(),
						Keyword: kw,
						Label:   "Veil of Summer — " + kw,
					}).Apply(ctx); err != nil {
						return err
					}
				}
				return nil
			}),
		),
	})
}

// anOpponentCastASpellOfColorThisTurn reports whether an opponent of the
// context's controller has cast a spell this turn that was one of `colors`,
// read off the cast tally: the colours each spell had as it became cast.
func anOpponentCastASpellOfColorThisTurn(ctx *effects.Context, colors ...string) bool {
	for _, id := range ctx.Opponents() {
		cast := ctx.Game.CastTallyFor(id).Colors
		for _, c := range colors {
			if c != "" && strings.Contains(cast, c) {
				return true
			}
		}
	}
	return false
}
