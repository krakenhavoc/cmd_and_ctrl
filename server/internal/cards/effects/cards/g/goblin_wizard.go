package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Goblin Wizard — Creature — Goblin Wizard {2}{R}{R}, 1/1 (The Dark, S82 OLD b858, #5638):
//
//	"{T}: You may put a Goblin permanent card from your hand onto the battlefield.
//	 {R}: Target Goblin gains protection from white until end of turn."
//
// Goblin Lackey's drop, on a {T} ability (so summoning sickness applies, CR 302.6): the card is
// chosen from the hand as the ability resolves and may be declined. The second row is mana-only and
// aims at any Goblin on the battlefield, the Wizard included, through the layered view.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "912c99a0-ee97-4bb9-8ab7-2e469d74fa03",
		Name:         "Goblin Wizard",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: You may put a Goblin permanent card from your hand onto the battlefield.",
			Purpose: game.Purpose{Answers: game.AnswerMakesBlocker},
			Cost:    effects.TapCost(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.PutFromHandOntoBattlefield{
					Match:    effects.Subtype("Goblin"),
					Optional: true,
					Label:    "Goblin Wizard — you may put a Goblin permanent card from your hand onto the battlefield",
				}.Apply(effects.NewContext(g, item))
			},
		}, {
			Label:   "{R}: Target Goblin gains protection from white until end of turn.",
			Purpose: effects.ForTargets(effects.BenefitUntilEOT(0, 0, 0, "protection from white")),
			Cost:    effects.ManaCost("{R}"),
			Targets: effects.TargetCreature("target Goblin", effects.Subtype("Goblin")),
			Effect:  effects.NeoB07TargetGetsUntilEOT("Goblin Wizard — protection from white until end of turn", 0, 0, "protection from white"),
		}},
	})
}
