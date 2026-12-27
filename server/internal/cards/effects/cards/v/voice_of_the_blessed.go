package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Voice of the Blessed — Creature — Spirit Cleric {W}{W}, 2/2 (Innistrad:
// Crimson Vow, #5495):
//
//	"Whenever you gain life, put a +1/+1 counter on this creature.
//	 As long as this creature has four or more +1/+1 counters on it, it
//	 has flying and vigilance.
//	 As long as this creature has ten or more +1/+1 counters on it, it has
//	 indestructible."
//
// The trigger is Ajani's Pridemate's (one counter per life-gain event, not
// per point). The three keywords are self-only layer-6 grants gated on the
// +1/+1 counters it has right now (Tom Bombadil's KeywordGrant shape), read
// live, so they stop the moment a counter is removed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "01e742ed-660c-43c6-b393-e589a54cbe1b",
		Name:         "Voice of the Blessed",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			voiceOfTheBlessedGrant(4, "flying", "Has flying while it has four or more +1/+1 counters on it."),
			voiceOfTheBlessedGrant(4, "vigilance", "Has vigilance while it has four or more +1/+1 counters on it."),
			voiceOfTheBlessedGrant(10, "indestructible", "Has indestructible while it has ten or more +1/+1 counters on it."),
		},
		Triggered: []game.TriggeredAbility{
			effects.LifeGainPaying(
				effects.WheneverYouGainLife("Voice of the Blessed — put a +1/+1 counter on it", effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1})),
				game.LifeGainPayoff{Counters: 1}),
		},
	})
}

// voiceOfTheBlessedCounters is "as long as this creature has n or more
// +1/+1 counters on it".
// voiceOfTheBlessedGrant is one of its keywords at n or more +1/+1
// counters. It reaches only Voice itself, and only by its count of +1/+1
// counters (#8709), so the trigger-order check doesn't read a counter on
// it as a change to the rules every other trigger resolves under.
func voiceOfTheBlessedGrant(n int, keyword, label string) game.StaticAbility {
	st := effects.KeywordGrant(voiceOfTheBlessedCounters(n), keyword)
	st.Label = label
	st.SelfOnly = true
	st.WhileOwnCounter = game.CounterPlusOne
	st.WhileOwnCounterAtLeast = n
	return st
}

func voiceOfTheBlessedCounters(n int) func(target *game.Card, g *game.Game, source *game.Card) bool {
	return func(target *game.Card, _ *game.Game, source *game.Card) bool {
		return target.InstanceID == source.InstanceID && target.Counters[game.CounterPlusOne] >= n
	}
}
