package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const freewindEquenautGrant = "freewind-equenaut/ping-a-combatant"

// Freewind Equenaut — Creature — Human Archer {2}{W}, 2/2 (Duel Decks: Phyrexia
// vs. the Coalition, S82 gap batch c016, #5562):
//
//	"Flying
//	 As long as this creature is enchanted, it has "{T}: This creature deals 2
//	 damage to target attacking or blocking creature.""
//
// Flying rides PrintedKeywords. "Enchanted" is Thran Golem's reading: an Aura,
// any player's, is attached to it right now. The ability is a granted activated
// ability (Flaring Flame-Kin's bundle), so the Equenaut itself is the damage's
// source and it ends the moment the last Aura leaves.
//
// No simplification.
func init() {
	const text = "{T}: This creature deals 2 damage to target attacking or blocking creature."
	enchanted := func(target *game.Card, g *game.Game, source *game.Card) bool {
		return effects.SelfOnly(target, g, source) && effects.Cmdr2B19AurasAttachedTo(g, source.Controller, source.InstanceID) > 0
	}
	effects.Register(effects.Spec{
		OracleID:        "028335db-58f6-47fe-8c6a-f336d0d91fb1",
		Name:            "Freewind Equenaut",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Grants: []effects.AbilityGrant{{
			Key: freewindEquenautGrant,
			Activated: []effects.ActivatedAbility{{
				Label:   text,
				Purpose: effects.ForTargets(effects.DamageToTarget(0, 2)),
				Cost:    effects.TapCost(),
				Targets: effects.TargetCreature("target attacking or blocking creature", effects.AttackingOrBlocking()),
				Effect:  effects.B33DamageChosenTargetFromSource(2),
			}},
			Text: text,
		}},
		Static: []game.StaticAbility{effects.GrantAbilities(enchanted, freewindEquenautGrant)},
	})
}
