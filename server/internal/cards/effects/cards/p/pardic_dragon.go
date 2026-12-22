package cardsp

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Pardic Dragon — Creature — Dragon {4}{R}{R}, 4/4 (Time Spiral, #5596):
//
//	"Flying
//	 {R}: This creature gets +1/+0 until end of turn.
//	 Suspend 2—{R}{R}
//	 Whenever an opponent casts a spell, if this card is suspended, that player
//	 may put a time counter on this card."
//
// Deep-Sea Kraken's trigger from exile (an intervening "if this card is
// suspended", CR 702.62b, 603.4) turned around: the casting player, not the
// Dragon's owner, is asked, and a yes puts a time counter on the same exiled
// object (CR 400.7). It delays the Dragon, and a Dragon whose last counter has
// come off is no longer suspended. Firebreathing is Akroma's.
//
// No simplification.
func init() {
	t := effects.InExile(effects.On(game.EventCast, effects.TspB1OpponentCastWhileSuspended,
		"Pardic Dragon — that player may put a time counter on this card", effects.AddTimeCounterToThisSuspended))
	t.OptionalPrompt = &game.TriggerOptionalPrompt{
		Question: "Pardic Dragon — put a time counter on it?",
		Chooser: func(ev game.Event, _ *game.Card, _ *game.Game) uuid.UUID {
			return ev.Actor
		},
	}
	effects.Register(effects.Spec{
		OracleID:        "a4fa2afe-52fc-4ad0-a694-693cb9c88096",
		Name:            "Pardic Dragon",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		SpecialActions:  []game.SpecialAction{effects.Suspend(2, "{R}{R}")},
		Triggered:       []game.TriggeredAbility{t},
		Activated: []effects.ActivatedAbility{{
			Label:   "{R}: This creature gets +1/+0 until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerPump, Pump: &game.Pump{Power: 1}},
			Cost:    effects.ManaCost("{R}"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				return effects.BoostUntilEOT{Target: ctx.Source(), Power: 1, Label: "Pardic Dragon — +1/+0"}.Apply(ctx)
			},
		}},
	})
}
