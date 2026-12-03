package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Audacious Knuckleblade — Creature — Ogre Warrior Wizard {G}{U}{R}, 4/4
// (Alchemy: Tarkir: Dragonstorm, S82 GAP7 batch f112, #6479):
//
//	"Exhaust — {2}{G}: Seek a card named Audacious Knuckleblade and put it
//	 onto the battlefield tapped.
//	 Exhaust — {1}{U}: Surveil 2, then untap this creature.
//	 Exhaust — {R}: Creatures you control gain haste until end of turn."
//
// Each is an exhaust ability: once per object (CR 702.177a). The first seeks
// (seek.go, seam S7-03) a copy by name straight onto the battlefield tapped;
// the second untaps the creature after the surveil has settled.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e4751e45-8bb6-4f21-9659-cc8c1eb22456",
		Name:         "Audacious Knuckleblade",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "Exhaust — {2}{G}: Seek a card named Audacious Knuckleblade and put it onto the battlefield tapped.",
				Purpose: game.Purpose{Answers: game.AnswerValue, Tutors: 1},
				Cost:    effects.ManaCost("{2}{G}"),
				Exhaust: true,
				Effect: effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					return effects.S82F112SeekOnto(ctx, func(c game.Card) bool { return c.Name == "Audacious Knuckleblade" }, 1, game.ZoneEntryOptions{Tapped: true})
				})),
			},
			{
				Label:   "Exhaust — {1}{U}: Surveil 2, then untap this creature.",
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Cost:    effects.ManaCost("{1}{U}"),
				Exhaust: true,
				Effect: effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					return effects.Surveil{N: 2, ThenTail: ctx.ItemTail(knuckleUntap)}.Apply(ctx)
				})),
			},
			{
				Label:   "Exhaust — {R}: Creatures you control gain haste until end of turn.",
				Purpose: game.Purpose{TeamPump: &game.Pump{Keywords: []string{"haste"}}, Answers: game.AnswerCombatGrant},
				Cost:    effects.ManaCost("{R}"),
				Exhaust: true,
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.GrantKeywordUntilEOT{
						Match:    effects.And(effects.Creature(), effects.YouControl()),
						Keywords: []string{"haste"},
						Label:    "Audacious Knuckleblade — haste",
					}.Apply(effects.NewContext(g, item))
				},
			},
		},
	})
}

var knuckleUntap = effects.CardTail("then/s82-gap7-f112-knuckleblade-untap", func(ctx *effects.Context, _ game.TailOutcome) error {
	return effects.UntapTarget{Target: ctx.Source()}.Apply(ctx)
})
