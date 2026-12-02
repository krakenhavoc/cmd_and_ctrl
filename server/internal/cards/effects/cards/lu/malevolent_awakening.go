package cardslu

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"

// Malevolent Awakening — Enchantment {1}{B}{B} (Odyssey, S82 gap batch d016,
// #5613):
//
//	"{1}{B}{B}, Sacrifice a creature: Return target creature card from your
//	 graveyard to your hand."
//
// The creature is a cost, sacrificed as the ability is activated (CR 602.2b).
// The target is chosen first (CR 601.2c), so the creature just sacrificed is not a
// legal choice; the card is returned only if it is still in the graveyard as the
// ability resolves (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "522fc178-d11a-4919-83b0-e58453e3a160",
		Name:         "Malevolent Awakening",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{B}{B}, Sacrifice a creature: Return target creature card from your graveyard to your hand.",
			Cost:    effects.Plus(effects.ManaCost("{1}{B}{B}"), effects.SacrificeACreature()),
			Targets: effects.TargetCardInGraveyard("target creature card in your graveyard", effects.Creature(), effects.YouOwn()),
			Effect:  effects.S82Mom16ReturnTargetToHand,
		}},
	})
}
