package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Devoted Caretaker — Creature — Human Cleric {W}, 1/2 (Odyssey, S82 gap batch
// d013, #5613):
//
//	"{W}, {T}: Target permanent you control gains protection from instant
//	 spells and from sorcery spells until end of turn."
//
// Protection from instants and from sorceries is the card-type protection the
// engine already grants (Sword of Wealth and Power); an instant or sorcery
// can only be a spell, so the two are the printed "instant spells" and
// "sorcery spells". The target must be legal as the ability goes on the stack
// and again as it resolves (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "654bcf7f-9325-4a4b-8a50-41fdd2b7e514",
		Name:         "Devoted Caretaker",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{W}, {T}: Target permanent you control gains protection from instant spells and from sorcery spells until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerSurvive, Targets: game.ForTargets(game.TargetPurpose{Slot: 0, UntilEndOfTurn: game.TargetBenefit})},
			Cost:    effects.Plus(effects.ManaCost("{W}"), effects.TapCost()),
			Targets: effects.TargetPermanent("target permanent you control", effects.YouControl()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				id := effects.FirstLegalBattlefieldTarget(ctx)
				if id == [16]byte{} {
					return nil
				}
				return effects.GrantKeywordUntilEOT{
					Target:   id,
					Keywords: []string{game.ProtectionFromCardType("Instant"), game.ProtectionFromCardType("Sorcery")},
					Label:    "Devoted Caretaker — protection from instant spells and from sorcery spells until end of turn",
				}.Apply(ctx)
			},
		}},
	})
}
