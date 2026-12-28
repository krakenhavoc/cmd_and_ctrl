package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const flaringFlameKinGrant = "flaring-flame-kin/firebreathing"

// Flaring Flame-Kin — Creature — Elemental Warrior {2}{R}, 2/2 (Conspiracy, S82
// gap batch c015, #5557):
//
//	"As long as this creature is enchanted, it gets +2/+2, has trample, and has
//	 "{R}: This creature gets +1/+0 until end of turn.""
//
// "Enchanted" is Thran Golem's reading: an Aura, any player's, is attached to it
// right now. The +2/+2 is layer 7c, the trample layer 6, and the firebreathing a
// granted activated ability (Scourge of the Nobilis's bundle, the Flame-Kin the
// source of the pump), all gated on the same count so they end the moment the
// last Aura leaves.
//
// No simplification.
func init() {
	const text = "{R}: This creature gets +1/+0 until end of turn."
	enchanted := func(target *game.Card, g *game.Game, source *game.Card) bool {
		return effects.SelfOnly(target, g, source) && effects.Cmdr2B19AurasAttachedTo(g, source.Controller, source.InstanceID) > 0
	}
	effects.Register(effects.Spec{
		OracleID:     "40832734-fa83-4c02-9fbf-4614ce2919b7",
		Name:         "Flaring Flame-Kin",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: flaringFlameKinGrant,
			Activated: []effects.ActivatedAbility{{
				Label:   text,
				Purpose: game.Purpose{Answers: game.AnswerPump, Pump: &game.Pump{Power: 1}},
				Cost:    effects.ManaCost("{R}"),
				Effect:  effects.ThisGetsUntilEndOfTurn(1, 0, "Flaring Flame-Kin — +1/+0 until end of turn"),
			}},
			Text: text,
		}},
		Static: []game.StaticAbility{
			{
				Label:     "As long as this creature is enchanted, it gets +2/+2.",
				Layer:     game.Layer7PT,
				SubLayer:  game.SubLayer7C_Modify,
				AppliesTo: enchanted,
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
					c.Power += 2
					c.Toughness += 2
				},
			},
			{
				Label:     "As long as this creature is enchanted, it has trample.",
				Layer:     game.Layer6Ability,
				AppliesTo: enchanted,
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
					c.Abilities = game.AppendKeywordAbility(c.Abilities, "trample")
				},
			},
			effects.GrantAbilities(enchanted, flaringFlameKinGrant),
		},
	})
}
