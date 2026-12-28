package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Maeve, Wearer of Many Hats — Legendary Creature — Human Peasant {1}{G}{W}, 1/1
// (Unknown Event playtest, gap7 f062, #6479):
//
//	"Any number of Role enchantments can be attached to Maeve, Wearer of Many Hats.
//	 (You don't sacrifice the old one when you attach a new one.)
//	 Maeve gets +1/+1 for each Role attached to it.
//	 Whenever you attach a Role to Maeve, draw a card."
//
// The first line is a layer-6 self static that sets Characteristic.AnyNumberOfRoles,
// which the Role state-based action (CR 704.5z, attach.go) reads off the host: a
// permanent with it keeps every Role, whoever controls them. The +1/+1 is a layer-7c
// self static counting the Roles attached to Maeve as the layers are applied, any
// player's. The trigger fires for a Role that becomes attached to Maeve under
// its controller's control (the attacher, as Whenever-you-attach cards read it),
// not for a Role already on her.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5216f55c-1e8c-4412-bd0e-d933a1b7aee1",
		Name:         "Maeve, Wearer of Many Hats",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			{
				Label:     "Any number of Role enchantments can be attached to Maeve, Wearer of Many Hats.",
				Layer:     game.Layer6Ability,
				AppliesTo: effects.SelfOnly,
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
					c.AnyNumberOfRoles = true
				},
			},
			{
				Label:     "Maeve gets +1/+1 for each Role attached to it.",
				Layer:     game.Layer7PT,
				SubLayer:  game.SubLayer7C_Modify,
				AppliesTo: effects.SelfOnly,
				Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
					n := 0
					for _, r := range g.BattlefieldCardsForEffect() {
						if !g.SeesForEffect(source.Controller, &r) {
							continue
						}
						if r.IsRole() && r.IsAttachedTo(source.InstanceID) {
							n++
						}
					}
					c.Power += n
					c.Toughness += n
				},
			},
		},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventAttach, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.Kind != game.EventAttach || ev.AlreadyAttached || ev.Target != source.InstanceID || ev.Actor != source.Controller {
					return false
				}
				role, ok := g.LookupCardForEffect(ev.CardID)
				return ok && role.IsRole()
			}, "Maeve, Wearer of Many Hats — draw a card", effects.Do(effects.DrawCards{N: 1})),
		},
	})
}
