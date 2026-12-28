package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Midnight Clock — Artifact {2}{U}:
//
//	"{T}: Add {U}.
//	 {2}{U}: Put an hour counter on this artifact.
//	 At the beginning of each upkeep, put an hour counter on this
//	 artifact.
//	 When the twelfth hour counter is put on this artifact, shuffle
//	 your hand and graveyard into your library, then draw seven
//	 cards. Exile this artifact."
//
// The counter kind is a free-form string (game/counter_types.go —
// unknown names round-trip without validation); "hour" needs no
// constant of its own for one card. Both counter-placing abilities
// share one closure since AddCounter needs the source's own instance
// ID, which is only known at resolution time (item.SourceCardID).
//
// The payoff is a trigger on the placement that CROSSES twelve
// (b12CounterTotalBefore reads the total before the event, so a
// thirteenth counter, or a placement that starts above twelve, fires
// nothing). It resolves as Echo of Eons does for one player: the hand
// and graveyard leave together as one tuck batch, the library is
// shuffled, seven cards are drawn, and the artifact is exiled if it is
// still the same permanent on the battlefield. The trigger does not
// need its source to resolve, so the shuffle and draw happen even if
// the Clock was removed in response.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c68faebc-b2cd-461b-b93e-e1fcd4816810",
		Name:         "Midnight Clock",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{U}",
			Label:    "Add {U}",
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}{U}: Put an hour counter on this artifact",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.ManaCost("{2}{U}"),
			Effect:  midnightClockPutHourCounter,
		}},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBeginUpkeep, func(_ game.Event, _ *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return true
			}, "Midnight Clock — put an hour counter", midnightClockPutHourCounter),
			effects.On(game.EventCounterPlaced, midnightClockTwelfthHour,
				"Midnight Clock — shuffle your hand and graveyard into your library, draw seven, exile this artifact",
				midnightClockPayoff),
		},
	})
}

// midnightClockPutHourCounter is shared by the activated ability and
// the upkeep trigger — both are "put an hour counter on this
// artifact" and nothing else. Package-level so neither stack item
// captures a *Card or *Game.
func midnightClockPutHourCounter(g *game.Game, item *game.StackItem) error {
	return effects.AddCounter{Target: item.SourceCardID, Kind: "hour", N: 1}.Apply(effects.NewContext(g, item))
}

// midnightClockTwelfthHour is "when the twelfth hour counter is put on
// this artifact": an hour-counter placement on the source whose new
// total reaches twelve from below.
func midnightClockTwelfthHour(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventCounterPlaced || ev.Target != source.InstanceID || ev.Label != "hour" || ev.Amount < 12 {
		return false
	}
	before := effects.B12CounterTotalBefore(ev, g)
	return before < 12
}

// midnightClockPayoff shuffles the controller's hand and graveyard into
// their library, draws seven, then exiles the Clock. What follows the
// tuck is continuation steps (#4162, CR 608.2c): the exile waits for a
// prompt the draw asks, such as a dredge offer.
func midnightClockPayoff(g *game.Game, item *game.StackItem) error {
	player := item.Controller
	ids := append(effects.AllHandCardIDs(g, player), effects.EchoOfEonsGraveyardCardIDs(g, player)...)
	return g.TuckCardsToLibraryKeyedForEffect(ids, game.TuckOptions{}, effects.NewContext(g, item).ItemTail(midnightClockTucked))
}

// midnightClockTucked runs the steps after the tuck, keyed (#4253 slice 10a).
var midnightClockTucked = effects.CardTail("then/midnight-clock-after-tuck", func(ctx *effects.Context, _ game.TailOutcome) error {
	return midnightClockAfterTuck.Run(ctx)
})

// midnightClockAfterTuck is "then draw seven cards. Exile Midnight Clock."
var midnightClockAfterTuck = effects.RegisterThenSteps("then-steps/midnight-clock-draw-then-exile",
	effects.Instruction(func(ctx *effects.Context) error {
		if err := ctx.Game.ShuffleLibraryForEffect(ctx.Controller()); err != nil {
			return err
		}
		return ctx.Game.DrawNForEffect(ctx.Controller(), 7)
	}),
	effects.Instruction(func(ctx *effects.Context) error {
		// A Clock that left and came back is a new object (CR 400.7).
		if !effects.SourceIsStillThisPermanent(ctx.Game, ctx.Item) {
			return nil
		}
		return ctx.Game.ExileCardForEffect(ctx.Item.SourceCardID)
	}),
)
