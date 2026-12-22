package cardsu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Urza's Science Fair Project — Artifact Creature — Construct {6}, 4/4
// (Unglued, S82 gap7 batch f021):
//
//	"{2}: Roll a six-sided die. This creature gets the indicated result.
//	 1 — It gets -2/-2 until end of turn.
//	 2 — Prevent all combat damage it would deal this turn.
//	 3 — It gains vigilance until end of turn.
//	 4 — It gains first strike until end of turn.
//	 5 — It gains flying until end of turn.
//	 6 — It gets +2/+2 until end of turn."
//
// The die goes through the dice door (RollDice) and the row reads the
// natural result as the tail runs. "It" is the creature itself: if it has
// left the battlefield by then, nothing happens (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d071d5ca-64a4-47bc-aeb1-dd2dbc46a6a3",
		Name:         "Urza's Science Fair Project",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}: Roll a six-sided die. This creature gets the indicated result.",
			Purpose: game.Purpose{Answers: game.AnswerPump | game.AnswerPrevent | game.AnswerCombatGrant, PreventsOnlyCombatDamage: true},
			Cost:    effects.ManaCost("{2}"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.RollDice{Sides: 6, N: 1, Then: urzasScienceFairProjectRolled}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}

var urzasScienceFairProjectRolled = effects.CardTail("dice/urzas-science-fair-project", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Rolls) == 0 {
		return nil
	}
	self := ctx.Source()
	if _, ok := effects.BattlefieldCardForEffect(ctx.Game, self); !ok {
		return nil
	}
	switch effects.DiceResult(o) {
	case 1:
		return effects.BoostUntilEOT{Target: self, Power: -2, Toughness: -2, Label: "Urza's Science Fair Project — -2/-2 until end of turn"}.Apply(ctx)
	case 2:
		return effects.PreventDamageFromSource{From: self, CombatOnly: true, Protect: effects.ShieldAnything,
			Label: "Urza's Science Fair Project — prevent all combat damage it would deal this turn"}.Apply(ctx)
	case 3:
		return effects.GrantKeywordUntilEOT{Target: self, Keywords: []string{"vigilance"}, Label: "Urza's Science Fair Project — vigilance until end of turn"}.Apply(ctx)
	case 4:
		return effects.GrantKeywordUntilEOT{Target: self, Keywords: []string{"first strike"}, Label: "Urza's Science Fair Project — first strike until end of turn"}.Apply(ctx)
	case 5:
		return effects.GrantKeywordUntilEOT{Target: self, Keywords: []string{"flying"}, Label: "Urza's Science Fair Project — flying until end of turn"}.Apply(ctx)
	case 6:
		return effects.BoostUntilEOT{Target: self, Power: 2, Toughness: 2, Label: "Urza's Science Fair Project — +2/+2 until end of turn"}.Apply(ctx)
	}
	return nil
})
