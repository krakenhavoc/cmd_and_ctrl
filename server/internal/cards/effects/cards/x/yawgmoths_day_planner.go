package cardsx

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Yawgmoth's Day Planner — Artifact {3}{B} (Mystery Booster 2 playtest):
//
//	"{T}, Pay 2 life: Add {B}{B}.
//	 You may cast spells from your graveyard. Only mana produced by
//	 abilities that caused you to lose life may be spent to cast spells
//	 this way. (Damage causes loss of life.)
//	 If a card would be put into your graveyard from anywhere, exile it
//	 instead."
//
// The mana ability pays its 2 life as a cost (CR 119.4). The graveyard
// permission is Yawgmoth's Agenda's standing one without lands, carrying
// the S11-08 source restriction (CastPermission.SpendOnlySources =
// ManaSourceLifeLoss): only mana a mana ability made while it caused its
// controller to lose life pays a cast through it — this card's own {B}{B},
// a painland's coloured mana, Ancient Tomb's {C}{C} — measured per
// activation, so damage that was prevented tags nothing. The replacement
// is Yawgmoth's Agenda's, for its controller's graveyard alone.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "22f5e27d-dc22-4acc-9189-c00d912c49e8",
		Name:         "Yawgmoth's Day Planner",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true, Life: 2},
			Produced: "{B}{B}",
			Label:    "Pay 2 life: Add {B}{B}",
		}},
		GatedCastPermissions: []game.CastPermissionGate{{
			Permission: game.CastPermission{
				Zone:             game.ZoneGraveyard,
				Filter:           game.PermissionFilter{NonLandOnly: true},
				SpendOnlySources: game.ManaSourceLifeLoss,
				Label:            "You may cast spells from your graveyard with mana from abilities that caused you to lose life (Yawgmoth's Day Planner)",
			},
		}},
		Replacements: []game.ReplacementEffect{
			effects.GraveyardBecomesExile{
				YoursOnly: true,
				Label:     "Yawgmoth's Day Planner: exile instead of your graveyard",
			}.Build(),
		},
	})
}
