package cardsu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Underdark Beholder — Creature — Beholder {4}{B}{B}, 6/6 (Mystery Booster 2 playtest, S82 gap7
// batch f043, #6479):
//
//	"Underdark Beholder enters the battlefield with ten eyestalk counters on it.
//	 If Underdark Beholder would be dealt damage, remove that many eyestalk counters from it instead.
//	 If you can't, sacrifice it.
//	 Whenever Underdark Beholder attacks, reveal cards from the top of your library until you reveal
//	 an instant, sorcery, or enchantment card with converted mana cost less than the number of eyestalk
//	 counters on Underdark Beholder. You may cast it without paying its mana cost. Shuffle your
//	 library."
//
// Vuzzle Spaceship's shape with a sacrifice clause: damage is replaced (CR 614.1a), so none is dealt,
// and the Beholder removes that many eyestalk counters, or, with fewer than that many, can't and is
// sacrificed. The attack trigger counts the counters as it resolves, reveals to the first matching
// card and offers a free cast during the resolution, then shuffles.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e6b5bf57-f03d-475c-874f-d6529c9aaf06",
		Name:         "Underdark Beholder",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{
			effects.OldB031SelfEntersWithCounters(effects.OldF043EyestalkCounter, 10),
			effects.ReplaceDamageDealtTo(effects.PreventionStatic{
				To:    effects.ToThisCreature,
				Then:  effects.OldF043RemoveThatManyEyestalkCountersOrSacrificeBody,
				Label: "Underdark Beholder — remove that many eyestalk counters instead of being dealt damage, or sacrifice it",
			}),
		},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventAttack, effects.ThisAttacked,
				"Underdark Beholder — reveal until an instant, sorcery or enchantment with mana value less than its eyestalk counters, may cast it free",
				effects.OldF043BeholderAttack),
		},
	})
}
