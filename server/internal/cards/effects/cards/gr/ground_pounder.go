package cardsgr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ground Pounder — Creature — Goblin Warrior {1}{G}, 2/2 (Unstable, S82 gap7
// f027):
//
//	"{3}{G}: Roll a six-sided die. This creature gets +X/+X until end of
//	 turn, where X is the result.
//	 Whenever you roll a 5 or higher on a die, this creature gains trample
//	 until end of turn."
//
// Its own die counts toward the trigger: the +X/+X waits in the roll's tail
// while the trample trigger goes on the stack above it. "Roll a 5 or higher"
// reads the result with the roll's modifier (CR 706.2) and never a planar die.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6cde5aa5-729f-40d3-a4c7-3516f9dbf7f5",
		Name:         "Ground Pounder",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}{G}: Roll a six-sided die. This creature gets +X/+X until end of turn, where X is the result.",
			Purpose: game.Purpose{Answers: game.AnswerPump},
			Cost:    effects.ManaCost("{3}{G}"),
			Effect:  effects.Do(effects.RollDice{Sides: 6, N: 1, Then: groundPounderRolled}),
		}},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventRollDie, groundPounderRolledFiveOrMore,
				"Ground Pounder — this creature gains trample until end of turn",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if !effects.OnBattlefield(g, item.SourceCardID) || ctx.IsNewSourceObject(item.SourceCardID) {
						return nil
					}
					return effects.GrantKeywordUntilEOT{Target: item.SourceCardID, Keywords: []string{"trample"}, Label: "Ground Pounder — trample"}.Apply(ctx)
				}),
		},
	})
}

// groundPounderRolledFiveOrMore is "whenever you roll a 5 or higher on a die".
func groundPounderRolledFiveOrMore(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
	return ev.Kind == game.EventRollDie && ev.PlanarFace == "" && ev.Actor != uuid.Nil &&
		ev.Actor == source.Controller && ev.RollResult() >= 5
}

// groundPounderRolled is the +X/+X. An on-disk key.
var groundPounderRolled = effects.CardTail("dice/ground-pounder-pump", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Rolls) == 0 {
		return nil
	}
	src := ctx.Source()
	if !effects.OnBattlefield(ctx.Game, src) || ctx.IsNewSourceObject(src) {
		return nil
	}
	x := effects.DiceResult(o)
	return effects.BoostUntilEOT{Target: src, Power: x, Toughness: x, Label: "Ground Pounder — +X/+X until end of turn"}.Apply(ctx)
})
