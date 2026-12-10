package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Tokenator — Legendary Creature — Human Advisor {2}{W}, 2/4 (Unknown
// Event playtest):
//
//	"Whenever The Tokenator attacks, you get two token counters. Then
//	 create a creature token with the color(s) and creature type of your
//	 choice. Its power and toughness are any combination equal to the
//	 number of token counters you have. (For example, if you have four
//	 token counters, it can be a 0/4, 1/3, 2/2, 3/1, or, if you're really
//	 sure, 4/0.)"
//
// A token defined by the card's own text (S82 seam S9-01, Q18 (a)), every
// characteristic of it chosen as it is created: the choices are answers on
// the creating effect, not data on a row. "Token counters" are a counter
// kind on the player (player_counters.go, ADR 0056 Decision 5), so a
// replacement of counters placed on a player applies.
//
// As the ability resolves the controller gets the two counters, then
// chooses one or more colours (ChooseColorsTail), then a creature type
// (ChooseCreatureTypeTail), then the token's power from 0 to the number of
// token counters they have then; its toughness is the rest. The token's
// name is its creature type (CR 111.4), as Riptide Replicator's. Each step
// is a registered tail carrying what was chosen before it, so a table
// waiting on a choice is a restore point.
//
// No simplification.
func init() {
	const oracle = "d862b479-49a2-4b5e-96b8-f3c514b22b0b"
	effects.Register(effects.Spec{
		OracleID:     oracle,
		Name:         "The Tokenator",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisAttacks("The Tokenator — you get two token counters, then create a creature token with the color(s), creature type, power and toughness of your choice",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if err := g.AddPlayerCounterByForEffect(item.Controller, item.Controller, tokenatorCounter, 2); err != nil {
						return err
					}
					effects.ChooseColorsTail(game.ColorForBenefit, g, item.Controller, item.SourceCardID,
						"The Tokenator — choose the token's color or colors", ctx.Tail(tokenatorColors))
					return nil
				}),
		},
	})
}

// tokenatorCounter is the player counter kind The Tokenator gives.
const tokenatorCounter = "token"

// tokenatorColors has the colours (Word, WUBRG letters); the creature type
// is asked next. An on-disk key: never renamed, never reused.
var tokenatorColors = effects.CardTail("then/tokenator-colors", func(ctx *effects.Context, o game.TailOutcome) error {
	if o.Tail.Word == "" {
		return nil
	}
	then := ctx.Tail(tokenatorType)
	then.Words = []string{o.Tail.Word}
	effects.ChooseCreatureTypeTail(ctx.Game, ctx.Controller(), ctx.Source(), "The Tokenator — choose the token's creature type", then)
	return nil
})

// tokenatorType has the creature type (Word) and the colours (Words[0]);
// the power is asked next, from 0 to the token counters the controller has.
// An on-disk key: never renamed, never reused.
var tokenatorType = effects.CardTail("then/tokenator-type", func(ctx *effects.Context, o game.TailOutcome) error {
	if o.Tail.Word == "" || len(o.Tail.Words) == 0 {
		return nil
	}
	n := 0
	if p := ctx.Game.PlayerByIDForEffect(ctx.Controller()); p != nil {
		n = p.Counters[tokenatorCounter]
	}
	return effects.ChooseNumber{
		Chooser:  ctx.Controller(),
		Min:      0,
		Max:      n,
		Question: "The Tokenator — choose the token's power (its toughness is the rest of your token counters)",
		Goal:     func(*effects.Context) int { return (n + 1) / 2 },
		Then:     tokenatorPower,
		Words:    []string{o.Tail.Words[0], o.Tail.Word},
		Nums:     []int{n},
	}.Apply(ctx)
})

// tokenatorPower creates the token: Words are the colours and the creature
// type, Nums[0] the token counters the split was asked over. An on-disk
// key: never renamed, never reused.
var tokenatorPower = effects.NumberThen("number/tokenator-power", func(ctx *effects.Context, r game.NumberAnswer) error {
	if len(r.Words) < 2 || len(r.Nums) < 1 {
		return nil
	}
	total := r.Nums[0]
	power := min(max(r.Number, 0), total)
	sub := r.Words[1]
	token := effects.RuleDefinedToken(game.Card{
		Name:      sub,
		TypeLine:  "Token Creature — " + sub,
		Power:     power,
		Toughness: total - power,
		Colors:    game.ColorSetLetters(r.Words[0]),
	})
	return ctx.Game.CreateTokenForEffect(ctx.Controller(), token, 1)
})
