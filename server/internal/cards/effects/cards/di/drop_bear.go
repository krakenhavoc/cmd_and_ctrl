package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Drop Bear — Creature — Koala Bear Horror {3}{R}{G}, */* (Unknown Event, S82
// gap7 f056, #6479):
//
//	"Flash, haste
//	 Drop Bear has power and toughness each equal to the number of Forests
//	 you control plus the number of Bears you control.
//	 When this creature enters, it fights up to one target creature."
//
// The power and toughness are a layer 7a characteristic-defining ability
// (Adeline's shape), counting Forests and Bears on every recompute; Drop
// Bear is itself a Bear. The fight is the shared Fight (CR 701.14), with up
// to one target, so no target means no fight.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "a5edc165-09ec-4136-9da3-8c97ff7d07e3",
		Name:            "Drop Bear",
		Purpose:         game.Purpose{Answers: game.AnswerRemove | game.AnswerMakesBlocker},
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash", "haste"},
		Static: []game.StaticAbility{{
			Label:    "Drop Bear has power and toughness each equal to the number of Forests you control plus the number of Bears you control.",
			Layer:    game.Layer7PT,
			SubLayer: game.SubLayer7A_CDA,
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.InstanceID == source.InstanceID
			},
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				n := 0
				forest, bear := source.TextSubtype("Forest"), source.TextSubtype("Bear")
				for _, p := range g.BattlefieldCardsForEffect() {
					if p.Controller == source.Controller && (p.HasSubtype(forest) || p.HasSubtype(bear)) {
						n++
						if p.HasSubtype(forest) && p.HasSubtype(bear) {
							n++
						}
					}
				}
				c.Power, c.Toughness = n, n
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisEnters("Drop Bear — it fights up to one target creature",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					target, ok := effects.B16FirstLegalTargetCard(ctx)
					if !ok {
						return nil
					}
					return effects.B10Fight(ctx, item.SourceCardID, target)
				}), effects.TargetCreature("up to one target creature").WithCount(0, 1)),
		},
	})
}
