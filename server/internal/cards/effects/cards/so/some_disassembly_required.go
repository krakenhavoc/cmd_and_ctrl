package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Some Disassembly Required — Enchantment {B} (Happy Holidays, hho):
//
//	"{B}, Sacrifice a creature: Distribute the sacrificed creature's keyword
//	 abilities among any number of other target creatures until end of
//	 turn. If it's December, you gain 1 life for each of those keywords."
//
// The division is announced as the ability is activated, with its targets
// and before its costs are paid (CR 601.2d through CR 602.2b): the
// activator names the creature to sacrifice and divides that creature's
// keyword abilities (game.KeywordAbilitiesOf: its keyword tokens, its rows
// marked as keyword abilities, and the keywords with neither) among the
// targets, each target at least one (game/keyword_division.go). "Other"
// target creatures: the sacrificed creature cannot be one. On resolution
// each still-legal target gains its share until end of turn; an illegal
// target's share is lost (CR 608.2b). "If it's December" reads the
// server's calendar (game/calendar_clock.go), and "each of those keywords"
// is each keyword ability divided.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "26eb864c-da34-4896-9e67-32efe441d28d",
		Name:         "Some Disassembly Required",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label: "{B}, Sacrifice a creature: Distribute the sacrificed creature's keyword abilities among any number of other target creatures until end of turn. " +
				"If it's December, you gain 1 life for each of those keywords.",
			Cost:                      effects.Plus(effects.ManaCost("{B}"), effects.SacrificeN(1, "a creature", effects.Creature())),
			Targets:                   effects.TargetCreature("any number of other target creatures").WithCount(0, 0),
			DividesSacrificedKeywords: true,
			Purpose:                   game.Purpose{Answers: game.AnswerSacOutlet},
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				n, err := effects.GiveDividedKeywordsUntilEOT(ctx, "Some Disassembly Required")
				if err != nil || !effects.ItIsDecember(ctx) {
					return err
				}
				return effects.GainLife{Player: ctx.Controller(), Amount: n}.Apply(ctx)
			},
		}},
	})
}
