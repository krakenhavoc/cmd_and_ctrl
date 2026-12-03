package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Jetpack Janitor — Creature — Human Employee {2}{W}, 3/2 (Unfinity, S82
// f159, #6479):
//
//	"Alpha strike (This creature has first strike as long as it's blocking or
//	 being blocked by a creature that comes after it alphabetically.)"
//
// A first strike grant to itself while it blocks a creature, or is blocked by
// one, whose name sorts strictly after its own (case ignored). Like Sting's
// conditional first strike it reads live block state (Card.IsBlockingAttacker)
// and wakes on EventBlock, so the keyword is there at the first-strike damage
// step and gone after combat. The names are the creatures' names (Card.Name; the layer pass is mid-way as this is read).
func init() {
	st := game.StaticAbility{
		Label: "Alpha strike — first strike as long as it's blocking or being blocked by a creature that comes after it alphabetically.",
		Layer: game.Layer6Ability,
		AppliesTo: func(target *game.Card, g *game.Game, source *game.Card) bool {
			if target.InstanceID != source.InstanceID || g.Battlefield == nil {
				return false
			}
			name := target.Name
			for i := range g.Battlefield.Cards {
				c := &g.Battlefield.Cards[i]
				if c.InstanceID == target.InstanceID || !c.IsCreature() {
					continue
				}
				if (target.IsBlockingAttacker(c.InstanceID) || c.IsBlockingAttacker(target.InstanceID)) &&
					effects.NameComesAfter(c.Name, name) {
					return true
				}
			}
			return false
		},
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
			c.Abilities = game.AppendKeywordAbility(c.Abilities, "first strike")
		},
		DependsOnEvents: []game.EventKind{game.EventBlock},
	}
	effects.Register(effects.Spec{
		OracleID:     "34b33741-90dc-45a7-b1fa-53eee4a24884",
		Name:         "Jetpack Janitor",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{st},
	})
}
