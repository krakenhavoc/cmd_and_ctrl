package cardsn

import (
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Noyd, Keeper of the Void — Legendary Creature — Alien Rabbit {B}, 2/2
// (Unknown Event, S8-20, #6479):
//
//	"When Noyd enters, if you don't have a timer running, start a 30-minute
//	 timer. When it runs out, Noyd delivers himself and all Food tokens you
//	 control to exile. You can't cast Noyd or create Food tokens for the
//	 rest of the game.
//	 Void — At the beginning of your end step, if a nonland permanent left
//	 the battlefield this turn or a spell was warped this turn, create a
//	 Food token."
//
// The timer is S7-27's real-time timer on the table clock (owner answer
// Q11 (a): the server's clock, standing still while the table is paused or
// a seat is disconnected); the enters trigger's "if" is intervening (CR
// 603.4), asked as it triggers and again as it resolves. "When it runs out"
// is a delayed trigger on that timer's EventWallTimerEnded (S8-20,
// game/wall_timer_end.go), which the lobby's tick announces while nobody
// acts. It exiles Noyd, if it is still the object that started the timer
// (CR 400.7), together with every Food token its controller controls, then
// bans the controller from casting spells named Noyd, Keeper of the Void and
// from creating Food tokens, for the rest of the game.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a77dfaf3-0f89-4765-a3ab-e56e653ee296",
		Name:         "Noyd, Keeper of the Void",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.InterveningIfYou("you don't have a timer running", func(g *game.Game, you uuid.UUID) bool {
				return !g.WallTimerRunningLocked(you)
			}, effects.WhenThisEnters("Noyd, Keeper of the Void — start a 30-minute timer", noydStartsATimer)),
			effects.AtYourEndStepIfVoid("Noyd, Keeper of the Void — create a Food token", func(g *game.Game, item *game.StackItem) error {
				return effects.CreateToken{Controller: item.Controller, Template: effects.FoodToken(), N: 1}.Apply(effects.NewContext(g, item))
			}),
		},
	})
}

// noydName is the name "You can't cast Noyd" bans.
const noydName = "Noyd, Keeper of the Void"

// noydStartsATimer starts the 30-minute timer and the delayed trigger that
// waits for it to run out.
func noydStartsATimer(g *game.Game, item *game.StackItem) error {
	timer, err := g.StartWallTimerForEffect(item.Controller, item.SourceCardID, 30*time.Minute)
	if err != nil {
		return err
	}
	g.ScheduleDelayedTriggerForEffect(game.DelayedTrigger{
		Controller:   item.Controller,
		SourceCardID: item.SourceCardID,
		Label:        "Noyd, Keeper of the Void — the timer ran out: exile Noyd and all Food tokens you control",
		On:           []game.EventKind{game.EventWallTimerEnded},
		Condition:    noydTimerRanOut,
		CondParams:   game.EffectParams{Object: game.ObjectRef{ID: timer}},
		Body:         noydDelivers,
		Params:       game.EffectParams{Object: item.SourceObject},
	})
	return nil
}

// noydTimerRanOut matches the end of the one timer this trigger waits for.
// An on-disk key: never renamed, never reused.
var noydTimerRanOut = game.DelayedCondition("noyd-keeper-of-the-void/timer-ran-out",
	func(ev game.Event, _ *game.DelayedTrigger, _ *game.Game, p game.EffectParams) bool {
		return ev.Kind == game.EventWallTimerEnded && p.Object.ID != uuid.Nil && ev.Source == p.Object.ID
	})

// noydDelivers is "Noyd delivers himself and all Food tokens you control to
// exile. You can't cast Noyd or create Food tokens for the rest of the
// game." Params.Object is Noyd as it was when the timer started. An on-disk
// key: never renamed, never reused.
var noydDelivers = game.DelayedBody("noyd-keeper-of-the-void/delivers",
	func(g *game.Game, item *game.StackItem, p game.EffectParams) error {
		you := item.Controller
		var ids []uuid.UUID
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID == p.Object.ID && c.ObjectEpoch == p.Object.Epoch {
				ids = append(ids, c.InstanceID)
				continue
			}
			if c.Controller == you && c.IsToken() && c.HasSubtype("Food") {
				ids = append(ids, c.InstanceID)
			}
		}
		if len(ids) > 0 {
			if err := g.ExileCardsKeyedForEffect(ids, game.KeyedTail{}); err != nil {
				return err
			}
		}
		ctx := effects.NewContext(g, item)
		if err := (effects.RestrictCasting{
			Player:   you,
			Rule:     game.CastBanRule{Kind: game.CastBanNamed, Filter: game.PermissionFilter{Named: noydName}},
			Label:    "Noyd, Keeper of the Void — you can't cast Noyd for the rest of the game",
			Duration: game.IndefiniteDuration(),
		}).Apply(ctx); err != nil {
			return err
		}
		g.CantCreateTokensOfSubtypeForEffect(item.SourceCardID, you, "Food", game.IndefiniteDuration(),
			"Noyd, Keeper of the Void — you can't create Food tokens for the rest of the game")
		return nil
	})
