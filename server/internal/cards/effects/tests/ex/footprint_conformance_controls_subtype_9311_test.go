package testsex

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_conformance_controls_subtype_9311_test.go — conformance cases
// for #9311's "if you control no Snakes" (effects.CondControlsSubtype),
// and for "if you control a Snake" with one there
// (TestFootprintStepsDoOnlyWhatTheyDeclare runs them).

func init() {
	noSnakes := effects.CondControlsSubtype{Subtype: "Snake", None: true}
	snake := effects.CreateToken{Template: effects.TokenCard("1/1 black Snake with deathtouch"), N: 1}
	for name, c := range map[string]conformanceCase{
		"If:controls no Snakes": ifCase(noSnakes, snake, func(_ *testing.T, g *game.Game, me *game.Player, _ uuid.UUID) {
			g.Battlefield.Cards = append(g.Battlefield.Cards, game.Card{InstanceID: uuid.New(), Name: "Conformance Elf",
				TypeLine: "Creature — Elf", Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
		}),
		"If:controls a Snake": ifCase(effects.CondControlsSubtype{Subtype: "Snake"}, snake, func(_ *testing.T, g *game.Game, me *game.Player, _ uuid.UUID) {
			g.Battlefield.Cards = append(g.Battlefield.Cards, game.Card{InstanceID: uuid.New(), Name: "Conformance Snake",
				TypeLine: "Creature — Snake", Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
		}),
	} {
		if _, taken := footprintConformanceCases[name]; taken {
			panic("two conformance cases named " + name)
		}
		footprintConformanceCases[name] = c
	}
}
