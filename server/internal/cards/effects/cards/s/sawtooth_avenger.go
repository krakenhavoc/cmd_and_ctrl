package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sawtooth Avenger — {5} Artifact Creature — Golem Construct 0/0 (Unknown
// Event, S82 gap7 f069, #6479):
//
//	"Megasunburst (This enters the battlefield with two +1/+1 counters on it
//	 for each color of mana spent to cast it)
//	 Remove three +1/+1 counters from Sawtooth Avenger: Sawtooth Avenger
//	 gains your choice of deathtouch, lifelink, or menace until end of turn."
//
// Megasunburst is sunburst counted twice: CR 702.44d has each instance
// work separately, so two instances seed two counters per colour spent.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:            "2a8b56cb-b972-4d88-b417-3984891b6253",
		Name:                "Sawtooth Avenger",
		Completeness:        effects.CompletenessFull,
		ReadsManaSpent:      game.ReadsOwnPayment,
		WantsDistinctColors: true,
		PrintedKeywords:     []string{game.KeywordSunburst, game.KeywordSunburst},
		Activated: []effects.ActivatedAbility{{
			Label:   "Remove three +1/+1 counters from this creature: It gains your choice of deathtouch, lifelink, or menace until end of turn.",
			Purpose: effects.GrantsOneOf(game.Purpose{Answers: game.AnswerCombatGrant}, 0, 0, sawtoothAvengerKeywords...),
			Cost:    effects.RemoveCountersFromThis(game.CounterPlusOne, 3),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.PickOption{
					Question: "Sawtooth Avenger gains which until end of turn?",
					Options:  []game.ChoiceOption{{Label: "Deathtouch"}, {Label: "Lifelink"}, {Label: "Menace"}},
					Grants:   sawtoothAvengerKeywords,
					ThenKey:  sawtoothAvengerAnswer,
				}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}

var sawtoothAvengerKeywords = []string{"deathtouch", "lifelink", "menace"}

// sawtoothAvengerAnswer grants the chosen keyword to the Avenger until end
// of turn. An on-disk key: never renamed.
var sawtoothAvengerAnswer = effects.OptionPickThen("option-pick/s82-old-f069-sawtooth-avenger-keyword", func(ctx *effects.Context, r game.OptionPicked) error {
	if r.Index < 0 || r.Index >= len(sawtoothAvengerKeywords) {
		return nil
	}
	return effects.GrantKeywordUntilEOT{Target: r.Source, Keywords: []string{sawtoothAvengerKeywords[r.Index]}}.Apply(ctx)
})
