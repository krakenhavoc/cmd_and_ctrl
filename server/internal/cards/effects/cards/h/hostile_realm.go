package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hostile Realm — Enchantment — Aura {2}{R} (Morningtide, #5592):
//
//	"Enchant land
//	 Enchanted land has "{T}: Target creature can't block this turn.""
//
// Barbed Field's granted activated ability on a land (ADR 0093), with Bola
// Warrior's can't-block body: the chosen creature, if still a legal target,
// can't block until end of turn (CR 514.2).
//
// No simplification.
func init() {
	const (
		key  = "hostile-realm/cant-block"
		text = "{T}: Target creature can't block this turn."
	)
	effects.Register(effects.Spec{
		OracleID:     "e7c3bd74-959c-4b07-b13d-30fe0f0ede2a",
		Name:         "Hostile Realm",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantLand(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Grants: []effects.AbilityGrant{{
			Key: key,
			Activated: []effects.ActivatedAbility{{
				Label:   text,
				Cost:    effects.TapCost(),
				Targets: effects.TargetCreature("target creature"),
				Purpose: effects.ForTargets(effects.CantBlockUntilEOT(0, 0, 0)),
				Effect:  effects.TargetCreatureCantBlockThisTurn("Hostile Realm — target creature can't block this turn"),
			}},
			Text: text,
		}},
		Static: []game.StaticAbility{effects.GrantAbilitiesToAttached(key)},
	})
}
