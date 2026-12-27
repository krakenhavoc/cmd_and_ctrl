package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Soulstealer Axe — Artifact — Equipment {1} (Alchemy: Innistrad, S82
// GAP7 batch f109, #6479):
//
//	"Equipped creature has trample.
//	 Whenever equipped creature deals combat damage to a player, seek a
//	 card with mana value equal to that damage.
//	 Equip {2}"
//
// "That damage" is the amount the creature dealt to the player, from the
// triggering event (CR 120.3); the controller of the Axe seeks, one card
// of the library at random whose mana value is that number (seek.go,
// seam S7-03).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "379f6017-b891-4ab0-9c37-fd1ceeafcacf",
		Name:         "Soulstealer Axe",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tutors: 1},
		Static:       []game.StaticAbility{effects.GrantToAttached("trample")},
		Triggered: []game.TriggeredAbility{{
			Watches:     []game.EventKind{game.EventDealDamage},
			DamageWatch: game.DamageWatch{CombatOnly: true},
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.AttachedCreatureDealtCombatDamageToPlayer(ev, source, g)
			},
			Key: "Soulstealer Axe — seek a card with mana value equal to that damage",
			Effect: func(g *game.Game, item *game.StackItem) error {
				n := 0
				if item.Trigger != nil {
					n = item.Trigger.Event.Amount
				}
				return effects.Seek{N: 1, Match: effects.S82F109ManaValueIs(n)}.Apply(effects.NewContext(g, item))
			},
		}},
		Activated: []effects.ActivatedAbility{effects.EquipAbility("{2}")},
	})
}
