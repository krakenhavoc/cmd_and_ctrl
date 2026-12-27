package cardsch

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Checks and Balances — Enchantment {2}{U} (Unglued, gap7 f046, #6479):
//
//	"Cast this spell only if there are three or more players in the game.
//	 Whenever a player casts a spell, each of that player's opponents may
//	 discard a card. If they do, counter that spell."
//
// The cast restriction counts the players still in the game. The trigger
// asks each of the caster's opponents in seat order, one after another, as
// it resolves; every one keeps their own "may" (a decline discards nothing),
// the answers are not influenced by the earlier ones (each is asked whether
// to discard whatever the others did), and "if they do" is read as "if one
// or more of them did": the spell is countered once, after the last has
// answered (CR 608.2c). A spell that has already left the stack is not
// countered (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7b1aadc2-58fc-4a21-a294-b7a64236d75b",
		Name:         "Checks and Balances",
		Completeness: effects.CompletenessFull,
		CastCondition: func(g *game.Game, _ uuid.UUID, _ game.Card) bool {
			n := 0
			for _, p := range g.Seats {
				if p != nil && !p.Eliminated {
					n++
				}
			}
			return n >= 3
		},
		CastConditionLabel: "Cast this spell only if there are three or more players in the game.",
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, effects.AnyPlayer, "Checks and Balances — each of that player's opponents may discard a card; if they do, counter that spell",
				func(g *game.Game, item *game.StackItem) error {
					if item.Trigger == nil {
						return nil
					}
					ev := item.Trigger.Event
					carry := []uuid.UUID{ev.CardID, uuid.Nil}
					for _, p := range g.Seats {
						if p != nil && !p.Eliminated && g.IsOpponent(ev.Actor, p.ID) {
							carry = append(carry, p.ID)
						}
					}
					return checksAndBalancesAsk(g, item, carry)
				}),
		},
	})
}

// checksAndBalancesDidDiscard marks, in the carried IDs, that an opponent
// discarded.
var checksAndBalancesDidDiscard = uuid.MustParse("00000000-0000-4000-8000-00000000c0de")

// checksAndBalancesAsk asks the next opponent in carry[2:], or counters the
// spell once none is left and one discarded.
func checksAndBalancesAsk(g *game.Game, item *game.StackItem, carry []uuid.UUID) error {
	ctx := effects.NewContext(g, item)
	if len(carry) <= 2 {
		if carry[1] == checksAndBalancesDidDiscard {
			return effects.CounterTarget{StackID: carry[0]}.Apply(ctx)
		}
		return nil
	}
	next := carry[2]
	rest := append(append([]uuid.UUID{}, carry[:2]...), carry[3:]...)
	return g.PlayerDiscardsThenKeyedForEffect(game.DiscardPrompt{
		Player:   next,
		Source:   ctx.Source(),
		N:        1,
		UpTo:     true,
		Question: "Checks and Balances — discard a card to counter that spell?",
		Asked:    game.NewAskedItem(item),
	}, checksAndBalancesAnswer, rest)
}

// checksAndBalancesAnswer records the answer and asks the next opponent. It
// is set in init, ahead of Register, because it and checksAndBalancesAsk
// refer to each other.
var checksAndBalancesAnswer game.DiscardThen

func init() {
	// An on-disk key: never renamed, never reused.
	checksAndBalancesAnswer = game.RegisterDiscardThen("choose-cards/checks-and-balances-answer", func(g *game.Game, r game.DiscardsDone) error {
		if r.Item == nil || len(r.Carry) < 2 {
			return nil
		}
		carry := append([]uuid.UUID{}, r.Carry...)
		if r.Discarded.Count() > 0 {
			carry[1] = checksAndBalancesDidDiscard
		}
		return checksAndBalancesAsk(g, r.Item, carry)
	})
}
