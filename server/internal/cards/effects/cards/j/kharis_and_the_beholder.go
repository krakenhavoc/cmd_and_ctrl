package cardsj

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Kharis & The Beholder — Legendary Creature — Dragon Eye Wizard
// {1}{G}{G}{W}{W}, 1/20 (Unknown Event playtest, gap7 f045, #6479):
//
//	"Flying
//	 When Kharis & The Beholder enters and at the beginning of your upkeep,
//	 create a 1/1 white Human creature token and make a charisma check.
//	 (Roll a d20.)
//	 • If the result plus the number of creatures you control is greater
//	   than 11, put a +1/+1 counter on each creature you control.
//	 • If the result is a natural 20, for each nonlegendary creature you
//	   control, create a token that's a copy of that creature."
//
// One trigger with two causes. The token is made first; the creatures are
// counted as the die is rolled (after the token, CR 608.2h) and added to the
// roll as its modifier (CR 706.2), so the table reads the sum. The second
// bullet reads the natural result, before any modifier. Both bullets run in
// order for one roll: the counters first, then the copies of the creatures
// as they then are, all made together (CR 608.2f).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "329f84dd-889c-4d03-a0bb-d96712ebcad8",
		Name:            "Kharis & The Beholder",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.OnAny([]game.EventKind{game.EventETB, game.EventBeginUpkeep},
				func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
					if ev.Kind == game.EventETB {
						return effects.Self(ev, source, lki, g)
					}
					return effects.ByYou(ev, source, lki, g)
				},
				"Kharis & The Beholder — create a 1/1 white Human creature token and make a charisma check",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if err := (effects.CreateToken{Template: effects.TokenCard("1/1 white Human"), N: 1}).Apply(ctx); err != nil {
						return err
					}
					n := effects.CountYouControl(ctx, effects.Creature())
					return effects.RollDice{Sides: 20, N: 1, Modifier: n, Then: kharisCharismaCheck}.Apply(ctx)
				}),
		},
	})
}

// kharisCharismaCheck is the two bullets, after the d20. An on-disk key:
// never renamed, never reused.
var kharisCharismaCheck = effects.CardTail("dice/kharis-and-the-beholder-charisma-check", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Rolls) == 0 {
		return nil
	}
	you := ctx.Controller()
	if effects.DiceResult(o) > 11 {
		for _, c := range ctx.Game.BattlefieldCardsForEffect() {
			if c.Controller == you && c.IsCreature() {
				if err := ctx.Game.AddCounterForEffect(c.InstanceID, game.CounterPlusOne, 1); err != nil {
					return err
				}
			}
		}
	}
	if o.Rolls[0] != 20 {
		return nil
	}
	var copies []uuid.UUID
	for _, c := range ctx.Game.BattlefieldCardsForEffect() {
		if c.Controller == you && c.IsCreature() && !c.IsLegendary() {
			copies = append(copies, c.InstanceID)
		}
	}
	if len(copies) == 0 {
		return nil
	}
	return effects.CreateTokenCopiesTogether{Controller: you, Copies: slices.Clone(copies)}.Apply(ctx)
})
