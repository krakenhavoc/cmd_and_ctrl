package cardsex

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Fioran Reformist — Creature — Human Advisor {2}{W}, 3/3 (Unknown Event
// playtest, S82 seam S8-13, #6479):
//
//	"When Fioran Reformist enters the battlefield, if a player is the
//	 monarch, get rid of the monarchy.
//	 Democracy is in effect until Fioran Reformist leaves the battlefield.
//	 (At the beginning of each player's end step, if they control more
//	 creatures than each other player, they draw a card. Players can't
//	 become the monarch.)"
//
// The entry trigger has an intervening "if" (CR 603.4): it triggers only
// while somebody is the monarch and does nothing if nobody is by the time it
// resolves; it then leaves the game with no monarch
// (game.ClearMonarchForEffect). Democracy is in effect exactly while the
// Reformist is on the battlefield, which is how a static ability works, and
// its reminder text says what it is: "players can't become the monarch"
// (Spec.PlayersCantBecomeMonarch, read live by the one gate every "becomes the
// monarch" passes), and the end-step draw, a trigger of the Reformist with its
// own intervening "if" about the player whose end step it is (that player
// controls strictly more creatures than every other player, counted through
// the layers as the step begins and again as the trigger resolves).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:                 "ac20e6be-0ccf-4dbb-94c6-30a2a2dbfe1b",
		Name:                     "Fioran Reformist",
		Completeness:             effects.CompletenessFull,
		PlayersCantBecomeMonarch: true,
		Triggered: []game.TriggeredAbility{
			effects.InterveningIf(
				effects.CondBoard{Name: "a player is the monarch", Test: func(ctx *effects.Context) bool { return ctx.Game.Monarch != uuid.Nil }},
				effects.On(game.EventETB, func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
					return effects.Self(ev, source, lki, g) && g.Monarch != uuid.Nil
				}, "Fioran Reformist — if a player is the monarch, get rid of the monarchy", func(g *game.Game, _ *game.StackItem) error {
					g.ClearMonarchForEffect()
					return nil
				})),
			effects.InterveningIf(
				effects.CondBoard{Name: "that player controls more creatures than each other player", Test: func(ctx *effects.Context) bool {
					return fioranMostCreatures(ctx.Game, effects.TriggeringActor(ctx.Item))
				}},
				effects.On(game.EventBeginEndStep, func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
					return fioranMostCreatures(g, ev.Actor)
				}, "Fioran Reformist — democracy: that player draws a card", func(g *game.Game, item *game.StackItem) error {
					return effects.DrawCards{Player: effects.TriggeringActor(item), N: 1}.Apply(effects.NewContext(g, item))
				})),
		},
	})
}

// fioranMostCreatures is "they control more creatures than each other
// player": strictly more than every other player in the game.
func fioranMostCreatures(g *game.Game, player uuid.UUID) bool {
	if player == uuid.Nil {
		return false
	}
	mine := effects.CreaturesControlledBy(g, player)
	for _, p := range g.Seats {
		if p == nil || p.ID == player || p.Eliminated {
			continue
		}
		if effects.CreaturesControlledBy(g, p.ID) >= mine {
			return false
		}
	}
	return true
}
