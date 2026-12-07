package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Grusilda, Monster Masher — Legendary Creature — Zombie Villain {3}{B}{R},
// 4/4 (The List, Unfinity Foil Edition, S8-18, #6479):
//
//	"Combined, enchanted, and equipped creatures you control have menace.
//	 {3}{B}{R}, {T}: Put two target creature cards from graveyards onto the
//	 battlefield combined into one creature under your control. (Its power
//	 is equal to their total power, its toughness is equal to their total
//	 toughness, and it has their names, mana costs, types, text boxes,
//	 etc.)"
//
// The activated ability is Monster Mash-Up's effect (game/combined.go). The
// static grants menace to each creature its controller controls that is
// combined (several cards combined into one, or an augmented host), has an
// Aura attached, or has an Equipment attached; a layer-6 grant read on
// every recompute.
//
// No simplification.
func init() {
	masherGrant := func(target *game.Card, g *game.Game, source *game.Card) bool {
		return target.IsCreature() && target.Controller == source.Controller &&
			(effects.IsCombinedCreature(target) || effects.IsEnchantedByAura(g, target.InstanceID) || effects.IsEquippedCreature(g, *target))
	}
	effects.Register(effects.Spec{
		OracleID:     "33b61f1f-190f-4d34-acfb-6301f8baf636",
		Name:         "Grusilda, Monster Masher",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.KeywordGrant(masherGrant, "menace")},
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}{B}{R}, {T}: Put two target creature cards from graveyards onto the battlefield combined into one creature under your control.",
			Cost:    effects.Plus(effects.ManaCost("{3}{B}{R}"), effects.TapCost()),
			Targets: effects.TargetTwoCreatureCardsFromGraveyards(),
			Effect:  effects.CombineTwoTargetCreatureCards,
		}},
	})
}
