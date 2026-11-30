package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sword of the Ages — Artifact {6} (Legends, S82 OLD batch 867, #5639):
//
//	"This artifact enters tapped.
//	 {T}, Sacrifice this artifact and any number of creatures you control: This
//	 artifact deals X damage to any target, where X is the total power of the
//	 creatures sacrificed this way, then exile this artifact and those creature
//	 cards."
//
// The variable sacrifice is #6121's (SacrificeAnyNumberOf beside
// SacrificeThis). X is the total last-known power of the sacrificed creatures
// (CR 608.2h), floored at zero (CR 107.1b); the Sword is the damage's source as
// it last existed. Afterwards the Sword and each sacrificed creature card still
// in a graveyard are exiled; tokens have already ceased to exist, and a card
// that went somewhere else (a replacement effect) is left where it is.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "201f2434-96b3-408c-a5ce-74d0675920ed",
		Name:         "Sword of the Ages",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.SelfEntersTapped()},
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}, Sacrifice this artifact and any number of creatures you control: This artifact deals X damage to any target, where X is the total power of the creatures sacrificed this way, then exile this artifact and those creature cards.",
			Cost:    effects.Plus(effects.TapCost(), effects.SacrificeThis(), effects.SacrificeAnyNumberOf("any number of creatures you control", effects.Creature())),
			Targets: effects.TargetAny(),
			Effect:  effects.OldB867SwordOfTheAges,
		}},
	})
}
