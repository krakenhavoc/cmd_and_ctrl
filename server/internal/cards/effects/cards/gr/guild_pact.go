package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Guild Pact — Instant {0} (Unknown Event playtest, S82 GAP8 g058, seam
// S8-33, #6479):
//
//	"Choose two colors. Add a mana of each of the chosen colors.
//	 At the beginning of your next upkeep, pay one mana of each of the chosen
//	 colors. If you don't, you lose the game."
//
// The two colours are Seal of the Guildpact's chain (a colour, then a colour
// other than the first, ChooseColorOtherThanTail), each adding its mana as it
// is chosen; the second tail then owes the Pact cycle's delayed payment
// (FutB1OwePact, Pact of Negation's pay-or-lose body) with the cost built from
// the pair, so the upkeep asks for exactly one mana of each chosen colour.
// The colours ride the tails as data (Word), so a prompt in the middle is a
// restore point.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "05df45f1-81b2-46ab-adfc-dd7b8f3cd642",
		Name:         "Guild Pact",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue, ManaOnly: true},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			effects.ChooseColorTail(game.ColorForMana, ctx.Game, item.Controller, item.SourceCardID,
				"Guild Pact — choose the first color", ctx.Tail(guildPactFirst))
			return nil
		},
	})
}

// The colour steps. Keyed: on-disk identities, never renamed or reused.
var (
	// guildPactFirst adds a mana of the first colour and asks for the second.
	guildPactFirst = effects.CardTail("tail/s82-gap8-g058-guild-pact-first-color", func(ctx *effects.Context, o game.TailOutcome) error {
		if o.Tail.Word == "" {
			return nil
		}
		if err := (effects.AddMana{Player: o.Tail.Player, Produced: "{" + o.Tail.Word + "}"}).Apply(ctx); err != nil {
			return err
		}
		effects.ChooseColorOtherThanTail(game.ColorForMana, ctx.Game, o.Tail.Player, o.Tail.Source,
			"Guild Pact — choose the second color", o.Tail.Word,
			game.KeyedTail{Ref: guildPactSecond, Player: o.Tail.Player, Source: o.Tail.Source, Words: []string{o.Tail.Word}})
		return nil
	})
	// guildPactSecond adds a mana of the second colour and owes the pact.
	guildPactSecond = effects.CardTail("tail/s82-gap8-g058-guild-pact-second-color", func(ctx *effects.Context, o game.TailOutcome) error {
		if o.Tail.Word == "" || len(o.Tail.Words) == 0 {
			return nil
		}
		if err := (effects.AddMana{Player: o.Tail.Player, Produced: "{" + o.Tail.Word + "}"}).Apply(ctx); err != nil {
			return err
		}
		return effects.FutB1OwePact(ctx, "Guild Pact", "{"+o.Tail.Words[0]+"}{"+o.Tail.Word+"}")
	})
)
