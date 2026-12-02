package cardsco

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Crazed Firecat — Creature — Elemental Cat {5}{R}{R}, 4/4 (Torment, S82 gap d002,
// #5612):
//
//	"When this creature enters, flip a coin until you lose a flip. Put a +1/+1
//	 counter on this creature for each flip you won."
//
// Okaun's flip-until-you-lose chain, ending in the counters.
//
// No simplification.
func init() {
	registerFirecatFlipped()
	effects.Register(effects.Spec{
		OracleID:     "ba7cc6be-e575-4592-ada7-bbad3ae2225b",
		Name:         "Crazed Firecat",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Crazed Firecat — flip a coin until you lose a flip; put a +1/+1 counter on it for each flip you won",
				firecatFlips("Crazed Firecat — call the coin flip (flip until you lose)")),
		},
	})
}

// firecatFlips is Crazed Firecat's "flip a coin until you lose a flip.
// Put a +1/+1 counter on this creature for each flip you won": one called flip
// at a time, each won flip asking the next, and the first lost flip ending the
// chain and putting the counters on the Firecat (if it is still the permanent
// the trigger came from).
func firecatFlips(question string) effects.Effect {
	return func(g *game.Game, item *game.StackItem) error {
		if item.Controller == uuid.Nil {
			return nil
		}
		s82OldD002FirecatFlip(g, item.Controller, item.SourceCardID, question, 0, game.NewAskedItem(item))
		return nil
	}
}

func s82OldD002FirecatFlip(g *game.Game, flipper, source uuid.UUID, question string, wins int, asked *game.AskedItem) {
	g.FlipCoinForEffect(game.CoinFlipSpec{
		Flipper:  flipper,
		Source:   source,
		Question: question,
		Wins:     wins,
		ThenKey:  s82OldD002FirecatFlipped,
		Words:    []string{question},
		Asked:    asked,
	})
}

// s82OldD002FirecatFlipped is the settled call: a won flip asks the next, the
// first lost one puts the counters on. An on-disk key, registered from init
// because its body queues itself.
var s82OldD002FirecatFlipped game.CoinFlipThen

func registerFirecatFlipped() {
	s82OldD002FirecatFlipped = effects.CoinFlipThen("coin-flip/s82-old-d002-crazed-firecat", func(ctx *effects.Context, r game.CoinFlipped) error {
		if effects.WonFirstFlip(r) {
			s82OldD002FirecatFlip(ctx.Game, r.Flipper, r.Source, effects.CarriedWord(r.Words, 0), r.Wins+1, game.NewAskedItem(r.Asked))
			return nil
		}
		if r.Wins == 0 || ctx.Item == nil || !effects.SourceIsStillThisPermanent(ctx.Game, ctx.Item) {
			return nil
		}
		return effects.AddCounter{Target: ctx.Source(), Kind: game.CounterPlusOne, N: r.Wins}.Apply(ctx)
	})
}
