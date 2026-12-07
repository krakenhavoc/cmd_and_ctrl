package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Cobra King — Legendary Creature — Snake Hawk Warrior {4}{G}{U}, 5/2
// (Unknown Event):
//
//	"At the beginning of each player's upkeep, create a 1/1 blue Serpent
//	 creature token named Cobra Coil. When you do, if you control five or
//	 more Snakes and/or Serpents, choose one —
//	 • Strike first — Target Snake or Serpent you control fights target
//	   creature an opponent controls.
//	 • Strike hard — Put a +1/+1 counter on each Snake and Serpent you
//	   control."
//
// The upkeep trigger makes the token; once it was made ("when you do"),
// and only if its controller then controls five or more Snakes and/or
// Serpents (an intervening "if", CR 603.4), a CR 603.12 reflexive modal
// trigger goes on the stack, its mode and each mode's targets chosen as it
// goes there (CR 603.3c, 603.3d). The count is checked again as it
// resolves: if it no longer holds, the trigger does nothing. Cobra Coil is
// a token its own text defines (owner answer Q18 a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b7773555-7e0f-44bd-8140-686ca71263c9",
		Name:         "The Cobra King",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtEachUpkeep("The Cobra King — create Cobra Coil", effects.Do(
				effects.Instruction(func(ctx *effects.Context) error {
					ctx.RecordStep(cobraKingSeqKey, nil, int(effects.B25LastEventSeq(ctx.Game)))
					return nil
				}),
				effects.CreateToken{Template: effects.TokenCard("1/1 blue Serpent named Cobra Coil"), N: 1},
				effects.Instruction(cobraKingWhenYouDo),
			)),
		},
	})
}

const cobraKingSeqKey = "the-cobra-king/seq"

// cobraKingWhenYouDo is "When you do, if you control five or more Snakes
// and/or Serpents, choose one": the token was made by this resolution (a
// token-created event for this player after the recorded sequence number).
func cobraKingWhenYouDo(ctx *effects.Context) error {
	rec := ctx.StepRecord(cobraKingSeqKey)
	if len(rec.Ns) == 0 {
		return nil
	}
	after := uint64(rec.Ns[0])
	made := false
	for _, ev := range ctx.Game.Events {
		if ev.Seq > after && ev.Kind == game.EventTokenCreated {
			if c, ok := ctx.Game.LookupCardForEffect(ev.CardID); ok && c.Controller == ctx.Controller() && c.Name == "Cobra Coil" {
				made = true
				break
			}
		}
	}
	if !made || !cobraKingFiveOrMore(ctx.Game, ctx.Controller()) {
		return nil
	}
	return effects.ReflexiveTrigger{Label: "The Cobra King — choose one", Body: cobraKingModes}.Apply(ctx)
}

// cobraKingSnakeOrSerpent is "Snake or Serpent", read through the layers
// and the card's text as it now says those words.
func cobraKingSnakeOrSerpent(c game.Card) bool {
	return c.HasSubtypeWord("Snake") || c.HasSubtypeWord("Serpent")
}

// cobraKingYours is every Snake and Serpent `you` control.
func cobraKingYours(g *game.Game, you uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Controller == you && cobraKingSnakeOrSerpent(c) {
			out = append(out, c.InstanceID)
		}
	}
	return out
}

func cobraKingFiveOrMore(g *game.Game, you uuid.UUID) bool {
	return len(cobraKingYours(g, you)) >= 5
}

var cobraKingModes = game.ReflexiveModalBody("reflexive/the-cobra-king-modes", func(_ uuid.UUID, _ game.EffectParams) *game.ModeSpec {
	snakeOrSerpent := func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return cobraKingSnakeOrSerpent(c) }
	return effects.ChooseOne(
		effects.ModeDoing("Strike first — Target Snake or Serpent you control fights target creature an opponent controls.",
			effects.Clauses(
				effects.TargetPermanent("target Snake or Serpent you control", effects.YouControl(), snakeOrSerpent),
				effects.TargetCreature("target creature an opponent controls", effects.OpponentControls()),
			),
			func(item *game.StackItem, ctx *effects.Context, occ int) error {
				if !cobraKingFiveOrMore(ctx.Game, ctx.Controller()) {
					return nil
				}
				return effects.FightTheModesTargets(item, ctx, occ)
			}),
		effects.ModeDoing("Strike hard — Put a +1/+1 counter on each Snake and Serpent you control.", nil,
			func(_ *game.StackItem, ctx *effects.Context, _ int) error {
				ids := cobraKingYours(ctx.Game, ctx.Controller())
				if len(ids) < 5 {
					return nil
				}
				for _, id := range ids {
					if err := (effects.AddCounter{Target: id, Kind: game.CounterPlusOne, N: 1}).Apply(ctx); err != nil {
						return err
					}
				}
				return nil
			}),
	)
})
