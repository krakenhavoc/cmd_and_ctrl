package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hana Kami — Creature — Spirit {G}, 1/1 (Champions of Kamigawa, #5603):
//
//	"{1}{G}, Sacrifice this creature: Return target Arcane card from your
//	 graveyard to your hand."
//
// Bonecaller Cleric's sacrifice cost with Gravedigger's return: the Kami is
// sacrificed as the ability is activated, and the target is an Arcane card in
// its controller's graveyard, picked as the ability goes on the stack. A card
// that has left the graveyard by resolution is skipped (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7ac433a7-c107-46de-b36b-d7419c9ec565",
		Name:         "Hana Kami",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{G}, Sacrifice this creature: Return target Arcane card from your graveyard to your hand.",
			Cost:    effects.Plus(effects.ManaCost("{1}{G}"), effects.SacrificeThis()),
			Targets: effects.TargetCardInGraveyard("target Arcane card from your graveyard", effects.YouOwn(), effects.Subtype("Arcane")),
			Effect:  effects.ReturnTargetCardToHand,
		}},
	})
}
