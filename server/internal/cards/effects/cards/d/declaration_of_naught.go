package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Declaration of Naught — Enchantment {U}{U} (#5592):
//
//	"As this enchantment enters, choose a card name.
//	{U}: Counter target spell with the chosen name."
//
// The name is the as-enters card-name prompt (Card.ChosenName). The
// ability's clause is OfSourcesChosenName, so only a spell with that name is
// a legal target when it is announced and when it resolves (CR 608.2b), read
// off the enchantment as it last existed if it has left (CR 608.2h). A spell
// whose name no longer matches is an illegal target and is not countered.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "55c71732-6ba1-401d-8759-4d64dae22133",
		Name:         "Declaration of Naught",
		Completeness: effects.CompletenessFull,
		AsEnters:     effects.ChooseCardNameAsEnters("Declaration of Naught — choose a card name"),
		Activated: []effects.ActivatedAbility{{
			Label:   "{U}: Counter target spell with the chosen name.",
			Purpose: game.Purpose{Answers: game.AnswerRemove, Targets: game.ForTargets(effects.CountersTarget(0))},
			Cost:    effects.ManaCost("{U}"),
			Targets: effects.WithTheChosenName(effects.TargetSpell("target spell with the chosen name")),
			Effect:  effects.CounterTheChosenSpell,
		}},
	})
}
