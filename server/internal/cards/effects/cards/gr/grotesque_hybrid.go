package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Grotesque Hybrid — Creature — Zombie {4}{B}, 3/3 (Torment, S82 gap d003, #5612):
//
//	"Whenever this creature deals combat damage to a creature, destroy that
//	 creature. It can't be regenerated.
//	 Discard a card: This creature gains flying and protection from green and from
//	 white until end of turn."
//
// Phage the Untouchable's combat-damage-to-a-creature trigger (the damaged
// creature is named as the object it was when the damage was dealt, CR 510.2), and
// a discard-cost grant of three keywords at once.
//
// No simplification.
func init() {
	const destroyLabel = "Grotesque Hybrid — destroy the creature it dealt combat damage to; it can't be regenerated"
	effects.Register(effects.Spec{
		OracleID:     "c37e69a7-5596-4dce-a3c9-41f899e05f24",
		Name:         "Grotesque Hybrid",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{{
			Watches:     []game.EventKind{game.EventDealDamage},
			DamageWatch: game.DamageWatch{CombatOnly: true},
			AppliesTo:   effects.ThisDealtCombatDamageToACreature,
			Key:         destroyLabel,
			Build: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
				item := game.NewTriggeredItem(source, destroyLabel)
				item.Params.Object = effects.DamagedCreatureRef(g, ev.Target)
				return item
			},
			Effect: effects.OldC003DestroyDamagedCreatureNoRegeneration,
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "Discard a card: This creature gains flying and protection from green and from white until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerCombatGrant | game.AnswerProtect, SurvivesSourceOnly: true},
			Cost:    effects.DiscardACard(),
			Effect: effects.S82OldD003GrantsUntilEOT("Grotesque Hybrid — flying and protection from green and from white until end of turn",
				"flying", game.ProtectionFromColor("G"), game.ProtectionFromColor("W")),
		}},
	})
}
