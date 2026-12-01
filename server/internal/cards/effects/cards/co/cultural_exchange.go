package cardsco

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Cultural Exchange — Sorcery {4}{U}{U} (Secret Lair Drop):
//
//	"Choose any number of creatures target player controls. Choose the same
//	 number of creatures another target player controls. Those players exchange
//	 control of those creatures. (This effect lasts indefinitely.)"
//
// Two player targets, the second distinct (Cruel Entertainment's clauses). As it
// resolves the SPELL'S CONTROLLER (not a target) is asked for any number of the
// first player's creatures, and then for exactly that many of the second player's
// (two keyed choose_cards runs, the second sized by the first's answer), so a
// restore at either question is a restore point. Neither is a target. "Any
// number" is capped at how many creatures the second player controls, the most
// the second choice can match. Control then changes pair by pair: each chosen
// creature of the first player is swapped with one of the second's
// (ExchangeControl, CR 701.12, indefinite, one timestamp per pair), which ends
// with the first player's creatures under the second player and the second's
// under the first. Nothing can happen between the choices and the exchange, so
// every creature chosen is still there to swap. A player who has left the game by
// resolution leaves the spell with nothing to do (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c85ba59f-2851-4c75-86db-da798334850c",
		Name:         "Cultural Exchange",
		Completeness: effects.CompletenessFull,
		Targets:      effects.Clauses(effects.TargetPlayer("target player"), effects.Distinct(effects.TargetPlayer("another target player"))),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			first, ok1 := ctx.ClauseTarget(0)
			second, ok2 := ctx.ClauseTarget(1)
			if !ok1 || !ok2 || first.Kind != game.TargetPlayer || second.Kind != game.TargetPlayer {
				return nil
			}
			mine := effects.PermanentsControlledByMatching(ctx.Game, first.ID, effects.Creature())
			theirs := effects.PermanentsControlledByMatching(ctx.Game, second.ID, effects.Creature())
			most := len(theirs)
			if len(mine) < most {
				most = len(mine)
			}
			if most == 0 {
				return nil
			}
			_, err := ctx.Game.ChooseCardsRunThenKeyedForEffect([]game.ChooseCardsPrompt{{
				Chooser:    ctx.Controller(),
				FromPlayer: first.ID,
				Source:     ctx.Source(),
				Question:   "Cultural Exchange — choose any number of creatures the first player controls",
				Cards:      mine,
				Min:        0,
				Max:        most,
				Zone:       game.ZoneBattlefield,
			}}, culturalExchangeFirstChoice, ctx.Source(), ctx.RunData([]uuid.UUID{first.ID, second.ID}))
			return err
		},
	})
}

// culturalExchangeFirstChoice is the first answer: ask for the same number of the
// second player's creatures. An on-disk key: never renamed, never reused.
var culturalExchangeFirstChoice = effects.RunThen("prompt-run/cultural-exchange-first", func(ctx *effects.Context, r game.RunDone) error {
	if len(r.Carry) < 2 {
		return nil
	}
	chosen := r.Picks().Cards()
	if len(chosen) == 0 {
		return nil
	}
	theirs := effects.PermanentsControlledByMatching(ctx.Game, r.Carry[1], effects.Creature())
	n := len(chosen)
	if len(theirs) < n {
		n = len(theirs)
	}
	if n == 0 {
		return nil
	}
	carry := append([]uuid.UUID{r.Carry[0], r.Carry[1]}, chosen...)
	_, err := ctx.Game.ChooseCardsRunThenKeyedForEffect([]game.ChooseCardsPrompt{{
		Chooser:    ctx.Controller(),
		FromPlayer: r.Carry[1],
		Source:     ctx.Source(),
		Question:   "Cultural Exchange — choose the same number of creatures the other player controls",
		Cards:      theirs,
		Min:        n,
		Max:        n,
		Zone:       game.ZoneBattlefield,
	}}, culturalExchangeSecondChoice, ctx.Source(), ctx.RunData(carry))
	return err
})

// culturalExchangeSecondChoice is the second answer: swap the two piles pair by
// pair. An on-disk key: never renamed, never reused.
var culturalExchangeSecondChoice = effects.RunThen("prompt-run/cultural-exchange-second", func(ctx *effects.Context, r game.RunDone) error {
	if len(r.Carry) < 3 {
		return nil
	}
	mine := r.Carry[2:]
	theirs := r.Picks().Cards()
	for i := 0; i < len(mine) && i < len(theirs); i++ {
		if err := (effects.ExchangeControl{A: mine[i], B: theirs[i], Label: "Cultural Exchange — exchange control"}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
})
