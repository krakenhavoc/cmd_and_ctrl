package testsex

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_conformance_dies_rewards_8743_test.go — a conformance case for
// each payout step of #8743, and the items each refuses.

var d8743HitTail = effects.CardTail("test/8743-conformance-hit", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) != 1 {
		return nil
	}
	return effects.AddCounter{Target: effects.TailCarry0(o), Kind: "hit", N: 1}.Apply(ctx)
})

func d8743Damage(_ *testing.T, g *game.Game, me *game.Player, src uuid.UUID) {
	ref, _ := g.PermanentRefForEffect(src)
	for i, p := range []uuid.UUID{me.ID, g.Seats[1].ID} {
		g.TurnTally.DamagedObjects = append(g.TurnTally.DamagedObjects, game.ObjectDamageRecord{Victim: ref, Amount: 2 + i, SourceController: p})
	}
}

func init() {
	for name, c := range map[string]conformanceCase{
		"DrawForEachCounterItHad":          {step: effects.DrawForEachCounterItHad{}, stamped: true, diedSource: true, diedPlusOneCounters: 2},
		"EachPlayerDrawsDamageDealtToThis": {step: effects.EachPlayerDrawsDamageDealtToThis{}, stamped: true, diedSource: true, setup: d8743Damage},
		"ExileTheDeadCardWithACounter":     {step: effects.ExileTheDeadCardWithACounter{Counter: "hit", Then: d8743HitTail}, exilesDead: true},
	} {
		if _, taken := footprintConformanceCases[name]; taken {
			panic("two conformance cases named " + name)
		}
		footprintConformanceCases[name] = c
	}
}

func TestDiesRewardStepsRefuseWhatTheyDontDescribe(t *testing.T) {
	hit := effects.ExileTheDeadCardWithACounter{Counter: "hit", Then: d8743HitTail}
	d8743Refusals(t, map[string]d8743Refusal{
		"a counted draw":                              {step: effects.DrawForEachCounterItHad{}},
		"a counted draw that names no object":         {step: effects.DrawForEachCounterItHad{}, item: d8743NoObject, refuses: true},
		"a draw per damage":                           {step: effects.EachPlayerDrawsDamageDealtToThis{}},
		"a draw per damage that names no object":      {step: effects.EachPlayerDrawsDamageDealtToThis{}, item: d8743NoObject, refuses: true},
		"exile with a counter":                        {step: hit},
		"exile with a counter, a commander":           {step: hit, change: d8743Commander, refuses: true},
		"exile with a counter, no triggering death":   {step: hit, item: d8743NoEvent, refuses: true},
		"exile with a counter, a melded card's piece": {step: hit, change: d8743Melded, refuses: true},
	})
}
