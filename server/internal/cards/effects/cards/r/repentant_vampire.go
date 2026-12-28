package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Repentant Vampire — Creature — Vampire {3}{B}{B}, 3/3 (Odyssey, S82 gap batch
// d019, #5613):
//
//	"Flying
//	 Whenever a creature dealt damage by this creature this turn dies, put a +1/+1
//	 counter on this creature.
//	 Threshold — As long as there are seven or more cards in your graveyard, this
//	 creature is white and has "{T}: Destroy target black creature.""
//
// Sengir Vampire's trigger. The threshold line is two statics read live against
// the controller's graveyard: a layer 5 colour change to white, and a grant of
// the destroy ability to itself.
func init() {
	const grant = "repentant-vampire/destroy-black"
	const text = "{T}: Destroy target black creature."
	self := func(target *game.Card, g *game.Game, source *game.Card) bool {
		return effects.SelfOnly(target, g, source) && effects.FraThresholdMet(g, source.Controller)
	}
	effects.Register(effects.Spec{
		OracleID:        "a5dabc98-0db9-4b4f-b2d2-f74dbd022d22",
		Name:            "Repentant Vampire",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventLTB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				_, died := effects.DiedCreature(ev, g)
				return died && ev.CardID != source.InstanceID && effects.DealtDamageByThisTurn(g, source.InstanceID, ev.CardID)
			}, "Repentant Vampire — put a +1/+1 counter on it",
				effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1})),
		},
		Grants: []effects.AbilityGrant{{
			Key: grant,
			Activated: []effects.ActivatedAbility{{
				Label:   text,
				Cost:    effects.TapCost(),
				Targets: effects.TargetCreature("target black creature", effects.OfColor("B")),
				Purpose: game.Purpose{Answers: game.AnswerRemove, DestroysTarget: true},
				Effect:  effects.DestroyFirstLegalCardTarget,
			}},
			Text: text,
		}},
		Static: effects.OnePrintedEffect("Threshold — As long as there are seven or more cards in your graveyard, this creature is white and has \"{T}: Destroy target black creature.\"",
			game.StaticAbility{
				Label:     "Threshold — this creature is white.",
				Layer:     game.Layer5Color,
				AppliesTo: self,
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
					c.Colors = append([]string(nil), source.TextColors("W")...)
				},
			},
			effects.GrantAbilities(self, grant),
		),
	})
}
