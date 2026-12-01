package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Rasputin Dreamweaver — Legendary Creature — Human Wizard {4}{W}{U}, 4/1
// (Legends, S82 #5639):
//
//	"Rasputin enters with seven dream counters on it.
//	 Remove a dream counter from Rasputin: Add {C}.
//	 Remove a dream counter from Rasputin: Prevent the next 1 damage that
//	 would be dealt to Rasputin this turn.
//	 At the beginning of your upkeep, if Rasputin started the turn
//	 untapped, put a dream counter on it.
//	 Rasputin can't have more than seven dream counters on it."
//
// The entry counters are an entry replacement (CR 614.1c). The first
// removal is a mana ability: no target, it adds mana, no stack (CR
// 605.1a). The second is Ursine Fylgja's charged shield (CR 615.7) on this
// object. The upkeep ability is an intervening "if" (CR 603.4), checked as
// it triggers and again as it resolves, against the turn-start stamp the
// engine takes before the untap step (StartedTurnUntappedForEffect): a
// Rasputin that was tapped as the turn began, or entered after, gets no
// counter. The cap is Rasputin's own static; the engine removes all but
// seven as a state-based action (CR 122.4, 704.5r), so a counter put on
// past seven still triggers what watches for it.
//
// No simplification.
func init() {
	const dream = "dream"
	effects.Register(effects.Spec{
		OracleID:     "fef452ee-9018-4175-bb79-476544e48433",
		Name:         "Rasputin Dreamweaver",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{
			effects.B10EntersWithCounters(dream, 7, "Rasputin enters with seven dream counters on it."),
		},
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{RemoveCounters: effects.RemoveCountersFromThis(dream, 1).RemoveCounters},
			Produced: "{C}",
			Label:    "Remove a dream counter from Rasputin: Add {C}.",
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "Remove a dream counter from Rasputin: Prevent the next 1 damage that would be dealt to Rasputin this turn.",
			Purpose: game.Purpose{Answers: game.AnswerPrevent},
			Cost:    effects.RemoveCountersFromThis(dream, 1),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.PreventNextDamage{Target: item.SourceCardID, Amount: 1, Label: "Rasputin Dreamweaver: prevent the next 1 damage"}.Apply(effects.NewContext(g, item))
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.InterveningIf(effects.SourceStartedTheTurnUntapped,
				effects.On(game.EventBeginUpkeep, func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
					return effects.ByYou(ev, source, lki, g) && g.StartedTurnUntappedForEffect(source.InstanceID)
				}, "Rasputin Dreamweaver — put a dream counter on it",
					effects.Do(effects.CounterOnThis{Kind: dream, N: 1}))),
		},
		Static: []game.StaticAbility{
			effects.CounterCap(dream, 7, "Rasputin can't have more than seven dream counters on it."),
		},
	})
}
