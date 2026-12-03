package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Phyrexian Scrapyard — Land (Alchemy):
//
//	"{T}: Add {C}.
//	 {1}, {T}, Discard a card: Conjure a card named Phyrexian Scrapyard into
//	 your hand.
//	 {2}, {T}, Sacrifice three lands named Phyrexian Scrapyard: Conjure a
//	 card named Soul of New Phyrexia onto the battlefield. Activate only as a
//	 sorcery."
//
// The third ability's {T} and its sacrifice of three Scrapyards (one of
// which may be this one, or three others) are one cost (CR 118.3). The
// conjured cards are real (ADR 0099 amendment 2026-11-24).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "99b7f9d0-02fd-4391-8ef9-89179bff9ef6",
		Name:         "Phyrexian Scrapyard",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{C}",
			Label:    "{T}: Add {C}.",
		}},
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{1}, {T}, Discard a card: Conjure a card named Phyrexian Scrapyard into your hand.",
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Cost:    effects.Plus(effects.ManaCost("{1}"), effects.TapCost(), effects.DiscardACard()),
				Effect: effects.Do(effects.CheckConjure("Phyrexian Scrapyard",
					effects.Conjure{Names: []string{"Phyrexian Scrapyard"}, Zone: game.ZoneHand})),
			},
			{
				Label:        "{2}, {T}, Sacrifice three lands named Phyrexian Scrapyard: Conjure a card named Soul of New Phyrexia onto the battlefield. Activate only as a sorcery.",
				Cost:         effects.Plus(effects.ManaCost("{2}"), effects.TapCost(), effects.SacrificeN(3, "three lands named Phyrexian Scrapyard", effects.Land(), effects.NamedCard("Phyrexian Scrapyard"))),
				SorcerySpeed: true,
				Effect: effects.Do(effects.CheckConjure("Phyrexian Scrapyard",
					effects.Conjure{Names: []string{"Soul of New Phyrexia"}, Zone: game.ZoneBattlefield})),
			},
		},
	})
}
