package cardsbu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Burning Cinder Fury of Crimson Chaos Fire — Enchantment {3}{R} (Unglued,
// gap7 f046, #6479):
//
//	"Whenever any player taps a permanent, that player chooses one of their
//	 opponents. The chosen player gains control of that permanent at the
//	 beginning of the next end step.
//	 At the beginning of each player's end step, if that player didn't tap
//	 any nonland permanents that turn, this enchantment deals 3 damage to
//	 that player."
//
// "Taps" is a permanent becoming tapped by a cost, an effect, a mana ability
// or an attack declaration (an attacker's tap has no tap event of its own, so
// the trigger also watches the attack, where the tap is counted); the tapper
// is the event's actor, else the player whose effect instructed it, else the
// permanent's controller. The tapper chooses among their own opponents as the
// trigger resolves; the delayed trigger gives the chosen player control of
// that same object (CR 400.7: a permanent that left is not given) at the next
// end step of any turn, for good (CR 611.2a). The damage is an intervening
// "if" (CR 603.4) on the end step's player, read from the turn tally of
// nonland permanents tapped (PlayerTurnTally.NonlandTapped).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9716976e-1b52-4351-932e-b99fe206afbd",
		Name:         "Burning Cinder Fury of Crimson Chaos Fire",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.OnAny([]game.EventKind{game.EventTapCard, game.EventAttack}, func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
				c, ok := g.LookupCardForEffect(ev.CardID)
				if !ok || !effects.OnBattlefield(g, ev.CardID) {
					return false
				}
				return ev.Kind == game.EventTapCard || c.Tapped
			}, "Burning Cinder Fury of Crimson Chaos Fire — the player who tapped it chooses one of their opponents, who gains control of it at the beginning of the next end step",
				func(g *game.Game, item *game.StackItem) error {
					if item.Trigger == nil {
						return nil
					}
					ev := item.Trigger.Event
					c, ok := g.LookupCardForEffect(ev.CardID)
					if !ok || !effects.OnBattlefield(g, ev.CardID) {
						return nil
					}
					tapper := ev.Actor
					if tapper == uuid.Nil {
						tapper = ev.TappedBy
					}
					if tapper == uuid.Nil {
						tapper = c.Controller
					}
					return effects.ChoosePlayer{
						Chooser:  tapper,
						Among:    effects.OpponentsOf(tapper),
						Question: "Burning Cinder Fury of Crimson Chaos Fire — choose an opponent to gain control of " + c.PublicName() + " at the beginning of the next end step",
						ThenKey:  burningCinderFuryChosen,
						Carry:    []uuid.UUID{ev.CardID},
					}.Apply(effects.NewContext(g, item))
				}),
			burningCinderFuryDamage(),
		},
	})
}

func burningCinderFuryActive(g *game.Game) *game.Player {
	if g.Turn.ActiveSeat < 0 || g.Turn.ActiveSeat >= len(g.Seats) {
		return nil
	}
	return g.Seats[g.Turn.ActiveSeat]
}

func burningCinderFuryDidntTap(g *game.Game) bool {
	p := burningCinderFuryActive(g)
	return p != nil && g.TurnTallyFor(p.ID).NonlandTapped == 0
}

// burningCinderFuryChosen schedules the control change. An on-disk key:
// never renamed, never reused.
var burningCinderFuryChosen = effects.ChoosePlayerThen("option-pick/burning-cinder-fury-chosen",
	func(ctx *effects.Context, chosen uuid.UUID, carry []uuid.UUID) error {
		if chosen == uuid.Nil || len(carry) == 0 {
			return nil
		}
		ref, ok := ctx.Game.PermanentRefForEffect(carry[0])
		if !ok {
			return nil
		}
		return effects.ScheduleDelayedTrigger{
			Label:  "Burning Cinder Fury of Crimson Chaos Fire — the chosen player gains control of the permanent",
			Cards:  []uuid.UUID{carry[0]},
			Body:   burningCinderFuryGive,
			Params: game.EffectParams{Player: chosen, Object: ref},
		}.Apply(ctx)
	})

var burningCinderFuryGive = game.DelayedBody("burning-cinder-fury/give-control",
	func(g *game.Game, item *game.StackItem, p game.EffectParams) error {
		if p.Object.ID == uuid.Nil || !effects.OnBattlefield(g, p.Object.ID) || g.ObjectEpochForEffect(p.Object.ID) != p.Object.Epoch {
			return nil
		}
		return effects.GainControl{Target: p.Object.ID, Controller: p.Player, Duration: game.IndefiniteDuration(),
			Label: "Burning Cinder Fury of Crimson Chaos Fire — gains control"}.Apply(effects.NewContext(g, item))
	})

// burningCinderFuryDamage is the end-step ability with its intervening "if"
// (CR 603.4) checked as it would trigger and again as it resolves.
func burningCinderFuryDamage() game.TriggeredAbility {
	t := effects.AtEachStep(game.StepEnd, "Burning Cinder Fury of Crimson Chaos Fire — 3 damage to that player",
		func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			p := burningCinderFuryActive(g)
			if p == nil {
				return nil
			}
			return effects.DealDamage{Source: ctx.Source(), Target: p.ID, Amount: 3}.Apply(ctx)
		})
	when := t.AppliesTo
	t.AppliesTo = func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
		return burningCinderFuryDidntTap(g) && when(ev, source, lki, g)
	}
	return effects.InterveningIf(effects.CondBoard{Name: "that player didn't tap any nonland permanents this turn", Test: func(ctx *effects.Context) bool {
		return burningCinderFuryDidntTap(ctx.Game)
	}}, t)
}
