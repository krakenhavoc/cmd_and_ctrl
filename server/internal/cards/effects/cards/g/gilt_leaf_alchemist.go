package cardsg

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gilt-Leaf Alchemist — Creature — Elf Druid {G}, 1/1 (Year of Lorwyn Eclipsed,
// Arena Alchemy; #6479):
//
//	"Deathtouch
//	 {T}: Conjure a card named Forest onto the battlefield. Activate only if two
//	 or more Elf cards are in your graveyard."
//
// The condition is the activation's own (checked as it is announced, CR 602.5d);
// "Elf" is a word of the Alchemist's text.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "c124bb23-5431-49f0-8217-7863856b3f4e",
		Name:            "Gilt-Leaf Alchemist",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"deathtouch"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Conjure a card named Forest onto the battlefield. Activate only if two or more Elf cards are in your graveyard.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.TapCost(),
			Condition: func(g *game.Game, controller, source uuid.UUID) bool {
				src, ok := g.LookupCardForEffect(source)
				p := g.PlayerByIDForEffect(controller)
				if !ok || p == nil || p.Graveyard == nil {
					return false
				}
				elf := src.TextSubtype("Elf")
				n := 0
				for _, c := range p.Graveyard.Cards {
					if c.HasSubtype(elf) {
						n++
					}
				}
				return n >= 2
			},
			Effect: effects.Do(effects.CheckConjure("Gilt-Leaf Alchemist", effects.Conjure{Names: []string{"Forest"}, Zone: game.ZoneBattlefield})),
		}},
	})
}
