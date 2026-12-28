package testsex

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_conformance_graveyard_sets_8743_test.go — a conformance case for
// each step of #8743 that reads a graveyard, and the cards each refuses.

func d8743Bury(p *game.Player, name, typeLine, oracle string) {
	p.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine, OracleID: oracle, Power: 1, Toughness: 1, Owner: p.ID, Controller: p.ID})
}

func init() {
	yard := func(g *game.Game, me *game.Player) {
		d8743Bury(me, "Conformance Forest", "Basic Land — Forest", "")
		d8743Bury(me, "Golgari Guildgate", "Land — Gate", effectstest.OracleByName("Golgari Guildgate"))
		d8743Bury(me, "Conformance Elf", "Creature — Elf", "")
		d8743Bury(g.Seats[1], "Conformance Island", "Basic Land — Island", "")
	}
	for name, c := range map[string]conformanceCase{
		"ReturnGraveyardTargets":              {step: effects.ReturnGraveyardTargets{N: 2}, graveyardTarget: "{1}{G}"},
		"ReturnYourGraveyardLandsTapped":      {step: effects.ReturnYourGraveyardLandsTapped{}, board: yard},
		"GainPerCreatureInGraveyardExileThis": {step: effects.GainPerCreatureInGraveyardExileThis{}, stamped: true, diedSource: true, board: yard},
		"ReturnTheDeadCardWithCounter":        {step: effects.ReturnTheDeadCardWithCounter{Counter: game.CounterFlying}, stamped: true, diedSource: true},
	} {
		if _, taken := footprintConformanceCases[name]; taken {
			panic("two conformance cases named " + name)
		}
		footprintConformanceCases[name] = c
	}
}

func TestGraveyardReadingStepsRefuseWhatTheyDontDescribe(t *testing.T) {
	bury := func(cards ...[3]string) func(*game.Game, *game.Player, *game.Card) {
		return func(g *game.Game, me *game.Player, _ *game.Card) {
			for _, c := range cards {
				d8743Bury(me, c[0], c[1], c[2])
			}
		}
	}
	lands, spider, moth := effects.ReturnYourGraveyardLandsTapped{}, effects.GainPerCreatureInGraveyardExileThis{}, effects.ReturnTheDeadCardWithCounter{Counter: game.CounterFlying}
	d8743Refusals(t, map[string]d8743Refusal{
		"no lands":                   {step: lands},
		"a plain land":               {step: lands, change: bury([3]string{"Forest", "Basic Land — Forest", ""})},
		"a land that asks a payment": {step: lands, refuses: true, change: bury([3]string{"Watery Grave", "Land — Island Swamp", effectstest.OracleByName("Watery Grave")})},
		"a land with a trigger":      {step: lands, refuses: true, change: bury([3]string{"Field of the Dead", "Land", effectstest.OracleByName("Field of the Dead")})},
		"two legendary lands of one name": {step: lands, refuses: true, change: bury(
			[3]string{"Boseiju", "Legendary Land", ""}, [3]string{"Boseiju", "Legendary Land", ""})},
		"a gain per creature":                {step: spider},
		"a gain per creature, a commander":   {step: spider, change: d8743Commander, refuses: true},
		"a gain per creature, a melded card": {step: spider, change: d8743Melded, refuses: true},
		"the dead card back":                 {step: moth},
		"the dead card back, a melded card":  {step: moth, change: d8743Melded, refuses: true},
		"the dead card back, no death":       {step: moth, item: d8743NoEvent, refuses: true},
	})
}
