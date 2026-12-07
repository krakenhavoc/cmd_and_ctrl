package cardss

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Seshiro the Anointed Avatar — Vanguard (MTGO Vanguard, hand +0, life -1):
//
//	"At the beginning of the game, choose a creature type. Creatures you
//	 control, creature spells you control, and creature cards you own in any
//	 zone other than the battlefield or the stack have the chosen type in
//	 addition to their other types."
//
// The choice is made before the opening hands are drawn (game/vanguard_pregame.go,
// declared as Spec.Pregame): its owner names a creature type from the CR 205.3m
// vocabulary, which becomes the vanguard's own NamedTribe; the deal waits for the
// answer, and a restart or a match's next game asks again. The statics are
// Biotransference's three layer 4 statics (CR 902.7, ADR 0232) adding that type
// once: to the creatures its owner controls, to the creature spells it controls
// on the stack, and to the creature cards it owns in a hand, library, graveyard,
// exile or the command zone. Until a type is chosen they add nothing. No
// simplification.
func init() {
	add := func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
		if source == nil || source.NamedTribe == "" || slices.Contains(c.Subtypes, source.NamedTribe) {
			return
		}
		c.Subtypes = append(c.Subtypes, source.NamedTribe)
	}
	effects.Register(effects.Spec{
		OracleID:     "f516b9cc-3e9f-4ddf-a139-f9fdf4eef722",
		Name:         "Seshiro the Anointed Avatar",
		Completeness: effects.CompletenessFull,
		Pregame:      &game.ConspiracyPregame{ChooseCreatureType: true},
		Static: []game.StaticAbility{
			{
				Label: "Creatures you control have the chosen type in addition to their other types.",
				Layer: game.Layer4Type,
				AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
					return target.Controller == source.Controller && target.IsCreature()
				},
				Apply: add,
			},
			{
				Label:        "Creature spells you control have the chosen type in addition to their other types.",
				Layer:        game.Layer4Type,
				AffectsZones: effects.SpellsOnTheStack(),
				AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
					return target.Controller == source.Controller && target.IsCreature()
				},
				Apply: add,
			},
			{
				Label:        "Creature cards you own in any zone other than the battlefield or the stack have the chosen type in addition to their other types.",
				Layer:        game.Layer4Type,
				AffectsZones: effects.CardsOffTheBattlefield(),
				AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
					return target.Owner == source.Controller && target.IsCreature()
				},
				Apply: add,
			},
		},
	})
}
