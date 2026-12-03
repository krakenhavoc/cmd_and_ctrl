package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Everythingamajig {5} — Artifact (Unstable, the 147e printing, S82 gap7 f167,
// #6479, oracle ee6abc45-daf8-4bb8-9788-0b08582e9ed7):
//
//	"Sacrifice a land: You gain 2 life.
//	 Sacrifice a creature: Add {C}{C}.
//	 {2}, Discard a card: Search your library for a card that shares a complete
//	 word in its name with the name of the discarded card, reveal it, put it
//	 into your hand, then shuffle."
//
// The second ability is a mana ability (CR 605.1a): it has no target, adds
// mana and is no loyalty ability. The search reads the discarded card from the
// payment record (CR 400.7j), and its name as it was in the hand. "A complete
// word" is a whole word of the name, with the punctuation at its ends and the
// case ignored; a hyphenated word is one word (Unstable). The search names a
// quality, so it may find nothing (CR 701.23b); the library is shuffled either
// way.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ee6abc45-daf8-4bb8-9788-0b08582e9ed7",
		Name:         "Everythingamajig",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{SacrificeOther: effects.SacrificeACreature().SacrificeOther},
			Produced: "{C}{C}",
			Label:    "Sacrifice a creature: Add {C}{C}",
			Answers:  game.AnswerSacOutlet,
		}},
		Activated: []effects.ActivatedAbility{
			{
				Label:   "Sacrifice a land: You gain 2 life.",
				Purpose: game.Purpose{Answers: game.AnswerValue, LifeGain: 2},
				Cost:    effects.B08SacrificeALand(),
				Effect:  effects.Do(effects.GainLife{Amount: 2}),
			},
			{
				Label:   "{2}, Discard a card: Search your library for a card that shares a complete word in its name with the name of the discarded card, reveal it, put it into your hand, then shuffle.",
				Purpose: game.Purpose{Answers: game.AnswerValue, Tutors: 1},
				Cost:    effects.Plus(effects.ManaCost("{2}"), effects.DiscardACard()),
				Effect: effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					discarded, ok := ctx.DiscardedCard()
					if !ok {
						return nil
					}
					name := discarded.Name
					return effects.SearchLibrary{
						Player:    ctx.Controller(),
						Predicate: func(c game.Card) bool { return effects.F167SharesAWord(c.Name, name) },
						Dest:      game.ZoneHand,
						Limit:     1,
						Reveal:    true,
						Shuffle:   true,
						Reason:    "Everythingamajig — search for a card that shares a complete word in its name with " + name,
					}.Apply(ctx)
				})),
			},
		},
	})
}
