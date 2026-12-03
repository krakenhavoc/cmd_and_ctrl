package cardse

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Echoing Cavern — Land — Cave (Alchemy: Lorwyn Eclipsed, S82 GAP7
// batch f107, #6479):
//
//	"As this land enters, choose a creature type.
//	 {T}: Add {C}.
//	 {T}: Add one mana of any color. Spend this mana only to cast spells of
//	 the chosen type.
//	 Exhaust — {4}, {T}: Seek a card of the chosen type."
//
// The type is chosen as the land enters (CR 614.12). The coloured mana can
// pay only for a spell with that type (a creature spell of it, or a kindred
// spell of it), and is unspendable until a type is named. The exhaust
// ability is once per object (CR 702.177); the seek (seek.go, seam S7-03)
// finds one card of the library that has the chosen creature type, a
// changeling card included, and nothing when none does.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bfdc086d-29d3-442f-823e-89947cce715e",
		Name:         "Echoing Cavern",
		Completeness: effects.CompletenessFull,
		AsEnters:     effects.ChooseCreatureTypeAsEnters("Echoing Cavern"),
		ManaAbilities: []effects.ManaAbility{
			{
				Cost:     effects.ManaAbilityCost{Tap: true},
				Produced: "{C}",
				Label:    "Add {C}",
			},
			{
				Cost:     effects.ManaAbilityCost{Tap: true},
				Produced: "{W|U|B|R|G}",
				Label:    "Add one mana of any color (spells of the chosen type only)",
				RestrictionsFunc: func(g *game.Game, _ uuid.UUID, source uuid.UUID) []string {
					return []string{game.ManaRestrictCast, game.ManaRestrictSubtype(g.NamedTribeOf(source))}
				},
			},
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "Exhaust — {4}, {T}: Seek a card of the chosen type.",
			Purpose: game.Purpose{Tutors: 1, Answers: game.AnswerValue},
			Exhaust: true,
			Cost:    effects.Plus(effects.ManaCost("{4}"), effects.TapCost()),
			Effect: effects.Do(effects.Instruction(func(ctx *effects.Context) error {
				tribe := ctx.Game.NamedTribeOf(ctx.Source())
				if tribe == "" {
					return nil
				}
				return effects.Seek{N: 1, Match: func(c game.Card) bool {
					for _, t := range game.CreatureTypesOf(&c) {
						if t == tribe {
							return true
						}
					}
					return false
				}}.Apply(ctx)
			})),
		}},
	})
}
