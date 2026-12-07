package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// hidden_picks.go — S8-21 (#6479): hidden picks and guesses on top of
// the secret choice round (game/secret_choice_round.go).
//
//   - SecretNumberAsk is one "secretly choose a number between lo and hi"
//     (or "guess the number") put to one player, and SecretNumberAnswer
//     reads it back off the result.
//   - AsEntersStandIn is the Context an "as this enters" hook starts a
//     round or a player choice from: the entering permanent's controller
//     and the permanent itself, with no stack item behind it (CR 614.12),
//     so a keyed continuation rebuilds the same stand-in.
//
// The round hides every answer from every other seat until the last one
// is in, so an opponent's guess is made without seeing the number; the
// engine, not a player, then compares them.

// SecretNumberAsk is a number ask for `voter`, between lo and hi; `goal`
// is what a bot answers (and a person's stepper opens on).
func SecretNumberAsk(voter uuid.UUID, question string, lo, hi, goal int) game.VoteAsk {
	return game.VoteAsk{
		Voter:    voter,
		Question: question,
		Number:   &game.VoteNumber{Min: lo, Max: hi, Goal: goal},
	}
}

// SecretNumberAnswer is the number given to ask `ask` of a round, and
// whether it was answered (an ask whose voter left records nothing).
func SecretNumberAnswer(r game.VoteResult, ask int) (int, bool) {
	b, ok := r.AnswerTo(ask)
	if !ok || b.Option != game.VoteNumberIndex {
		return 0, false
	}
	return b.Number, true
}

// AsEntersStandIn is the Context for a prompt asked from an AsEnters hook:
// the permanent's controller as "you" and the permanent as the source.
func AsEntersStandIn(g *game.Game, card *game.Card) *Context {
	return KeyedContext(g, card.Controller, card.InstanceID)
}

// TargetableOpponents is the opponents of `controller` that `source` could
// target ("target opponent" asked outside a stack item, as Power Level
// Analyzer's as-enters clause asks it): hexproof, shroud and table-wide
// bars are honoured the way the targeting walk honours them.
func TargetableOpponents(ctx *Context, controller uuid.UUID, source *game.Card) []uuid.UUID {
	var out []uuid.UUID
	for _, p := range OpponentsInTurnOrder(ctx.Game, controller) {
		if ctx.Game.CanPlayerBeTargetedByForEffect(p, game.SourceObject(controller, source)) {
			out = append(out, p)
		}
	}
	return out
}

// ExiledUntilSourceLeavesToHand is the continuation of a hand pick exiled
// "until <this> leaves the battlefield" (Kitesail Freebooter's shape, The
// River Warlock): the exile linked the card to the source object (CR
// 607.2a), and the card returns to its owner's hand when that object
// leaves (CR 610.3). `key` is the card's on-disk key; `label` names the
// return in the log.
func ExiledUntilSourceLeavesToHand(key, label string) game.RevealedPickThen {
	return RevealedPickThen(key, func(ctx *Context, pick game.RevealedPick) error {
		if len(pick.Chosen) == 0 {
			return nil
		}
		id := pick.Chosen[0].InstanceID
		c, ok := ctx.Game.LookupCardForEffect(id)
		if !ok || c.ExiledWith.ID == uuid.Nil {
			return nil
		}
		ctx.Game.ScheduleUntilReturnForEffect(id, game.UntilReturn{
			Controller:   pick.Chooser,
			SourceCardID: pick.Source,
			Label:        label,
			Leaves:       game.ObjectRef(c.ExiledWith),
			ToHand:       true,
		})
		return nil
	})
}
