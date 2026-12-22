package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Petradon — Creature — Nightmare Beast {6}{R}{R}, 5/6 (Torment, #5612):
//
//	"When this creature enters, exile two target lands.
//	 When this creature leaves the battlefield, return the exiled cards to
//	 the battlefield under their owners' control.
//	 {R}: This creature gets +1/+0 until end of turn."
//
// Fiend Hunter's pair of triggers with two land targets: the enters
// trigger exiles each target still legal as it resolves (CR 608.2b),
// recorded against this trigger's label, and the leaves trigger returns
// every card so exiled that is still in exile, together, each under its
// owner's control. If Petradon leaves before the exile resolves, the
// return finds nothing and the lands stay exiled.
//
// No simplification.
func init() {
	const exileLabel = "Petradon — exile two target lands"
	enters := effects.Targeting(
		effects.On(game.EventETB, effects.Self, exileLabel, effects.ExileEveryLegalCardTarget),
		effects.TargetPermanent("two target lands", effects.Land()).WithCount(2, 2))
	effects.Register(effects.Spec{
		OracleID:     "ef2e711f-7362-4eed-8f91-f3d653e7f434",
		Name:         "Petradon",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			enters,
			effects.On(game.EventLTB, effects.Self, "Petradon — return the exiled cards to the battlefield under their owners' control",
				effects.B41ReturnCardsExiledWithToTheBattlefield(exileLabel)),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{R}: This creature gets +1/+0 until end of turn.",
			Cost:    effects.ManaCost("{R}"),
			Purpose: game.Purpose{Answers: game.AnswerPump, Pump: &game.Pump{Power: 1}},
			Effect:  effects.ThisGetsUntilEndOfTurn(1, 0, "Petradon — +1/+0 until end of turn"),
		}},
	})
}
