package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mortiphobia — Enchantment {1}{B}{B} (Torment, #5612):
//
//	"{1}{B}, Discard a card: Exile target card from a graveyard.
//	 {1}{B}, Sacrifice this enchantment: Exile target card from a graveyard."
//
// Two activated abilities with the same effect: the discard (or the
// sacrifice) is paid at announce (CR 602.2b) and the target card, if it is
// still in a graveyard as the ability resolves (CR 608.2b), is exiled.
//
// No simplification.
func init() {
	row := func(label string, cost game.AbilityCost) effects.ActivatedAbility {
		return effects.ActivatedAbility{
			Label:   label,
			Cost:    cost,
			Targets: effects.TargetCardInGraveyard("target card from a graveyard"),
			Purpose: effects.ForTargets(game.TargetPurpose{Slot: 0, Exiles: true}),
			Effect:  effects.ExileTargetCards,
		}
	}
	effects.Register(effects.Spec{
		OracleID:     "4fb8312c-058a-415c-93ab-59d37ebad270",
		Name:         "Mortiphobia",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			row("{1}{B}, Discard a card: Exile target card from a graveyard.", effects.Plus(effects.ManaCost("{1}{B}"), effects.DiscardACard())),
			row("{1}{B}, Sacrifice this enchantment: Exile target card from a graveyard.", effects.Plus(effects.ManaCost("{1}{B}"), effects.SacrificeThis())),
		},
	})
}
