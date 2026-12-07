package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gix — Vanguard (Vanguard series, hand -2, life +18):
//
//	"{3}: Return target creature card from your graveyard to your hand."
//
// An activated ability of a vanguard, activated from its owner's command zone
// (CR 902.7, ADR 0232), at any time its owner has priority and as often as
// they can pay. The target is a creature card in its owner's own graveyard,
// chosen as the ability goes on the stack (CR 602.2b) and re-checked as it
// resolves (CR 608.2b). No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2bf0d278-4678-4c6b-b447-d4b025f9b27a",
		Name:         "Gix",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}: Return target creature card from your graveyard to your hand.",
			Zones:   effects.VanguardZone,
			Cost:    effects.ManaCost("{3}"),
			Targets: effects.TargetCardInGraveyard("target creature card from your graveyard", effects.Creature(), effects.YouOwn()),
			Effect:  effects.ReturnFirstLegalGraveyardTargetToHand,
		}},
	})
}
