package cardsso

import (
	"strconv"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	sparkFiendTotalNote = "spark-fiend-total:"
	sparkFiendStopNote  = "spark-fiend-stop:"
)

// Spark Fiend — Creature — Beast {4}{R}, 5/6 (Unglued):
//
//	"When this creature enters, roll two six-sided dice. If you rolled 2,
//	 3, or 12, sacrifice this creature. If you rolled 7 or 11, don't roll
//	 dice for this creature during any of your following upkeeps. If you
//	 rolled any other total, note that total.
//	 At the beginning of your upkeep, roll two six-sided dice. If you
//	 rolled 7, sacrifice this creature. If you roll the noted total,
//	 don't roll dice for this creature during any of your following
//	 upkeeps. Otherwise, do nothing."
//
// The noted total and "don't roll any more" are notes on the Fiend
// (Card.Notes, per object: a Fiend that leaves and returns is a new object
// with nothing noted, CR 400.7). The upkeep trigger still triggers every
// upkeep, but its roll is not made once the stop note is there.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "97e2f8a3-dec4-4a45-a463-78d23fc03f0d",
		Name:         "Spark Fiend",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Spark Fiend — roll two six-sided dice", effects.Do(effects.RollDice{Sides: 6, N: 2, Then: sparkFiendEntered})),
			effects.AtYourUpkeep("Spark Fiend — roll two six-sided dice", func(g *game.Game, item *game.StackItem) error {
				if !effects.SourceIsStillThisPermanent(g, item) {
					return nil
				}
				if _, stopped := g.PrefixedNoteForEffect(item.SourceCardID, sparkFiendStopNote); stopped {
					return nil
				}
				return effects.RollDice{Sides: 6, N: 2, Then: sparkFiendUpkeep}.Apply(effects.NewContext(g, item))
			}),
		},
	})
}

func sparkFiendTotal(rolls []int) int {
	t := 0
	for _, r := range rolls {
		t += r
	}
	return t
}

// sparkFiendEntered is the entry clause after the dice.
var sparkFiendEntered = effects.DiceTail("dice/s82-old-f020-spark-fiend-enters", func(ctx *effects.Context, rolls []int) error {
	total := sparkFiendTotal(rolls)
	switch total {
	case 2, 3, 12:
		return effects.SacrificeThisIfStillOnBattlefield(ctx.Game, ctx.Item)
	case 7, 11:
		ctx.Game.SetPrefixedNoteForEffect(ctx.Source(), sparkFiendStopNote, "1")
	default:
		ctx.Game.SetPrefixedNoteForEffect(ctx.Source(), sparkFiendTotalNote, strconv.Itoa(total))
	}
	return nil
})

// sparkFiendUpkeep is the upkeep clause after the dice.
var sparkFiendUpkeep = effects.DiceTail("dice/s82-old-f020-spark-fiend-upkeep", func(ctx *effects.Context, rolls []int) error {
	total := sparkFiendTotal(rolls)
	if total == 7 {
		return effects.SacrificeThisIfStillOnBattlefield(ctx.Game, ctx.Item)
	}
	if noted, ok := ctx.Game.PrefixedNoteForEffect(ctx.Source(), sparkFiendTotalNote); ok && noted == strconv.Itoa(total) {
		ctx.Game.SetPrefixedNoteForEffect(ctx.Source(), sparkFiendStopNote, "1")
	}
	return nil
})
