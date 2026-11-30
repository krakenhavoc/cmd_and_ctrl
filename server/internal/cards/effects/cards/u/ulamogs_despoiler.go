package cardsu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ulamog's Despoiler — Creature — Eldrazi Processor {6}, 5/5 (Battle for
// Zendikar, #5547):
//
//	"As this creature enters, you may put two cards your opponents own
//	 from exile into their owners' graveyards. If you do, this creature
//	 enters with four +1/+1 counters on it."
//
// CR 614.1c makes "as this enters" a replacement effect, and CR 614.12
// puts the choice before the creature is on the battlefield. So this is
// the EntryCardChoice of ADR 0170 with its exile action
// (game.EntryCardExileToGraveyard, the amendment of 2026-11-30): the
// prompt names cards in exile that an opponent owns (CR 400.1, one shared
// exile zone), none or exactly two (AllOrNone), they are put into their
// owners' graveyards as one move, and only when both really got there
// does the creature enter with the four counters. A replacement that
// keeps a card in exile (Rest in Peace) makes "if you do" fail.
//
// No simplification.
func init() {
	const name = "Ulamog's Despoiler"
	effects.Register(effects.Spec{
		OracleID:     "e0457123-7ba1-44fa-8e0d-6f1f17534b29",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{
			effects.AsEntersChoosePermanents(name,
				"Ulamog's Despoiler — as it enters, you may put two cards your opponents own from exile into their owners' graveyards. If you do, it enters with four +1/+1 counters on it.",
				&game.EntryCardChoice{
					Action:       game.EntryCardExileToGraveyard,
					OpponentsOwn: true,
					AllOrNone:    true,
					Min:          0,
					Max:          2,
					Then:         ulamogsDespoilerCounters,
				}),
		},
	})
}

// ulamogsDespoilerCounters is the entry's Then, run only when both cards
// reached a graveyard: four +1/+1 counters as the creature enters.
func ulamogsDespoilerCounters(_ *game.Game, ev *game.ReplacementEvent, picked []uuid.UUID) error {
	if len(picked) == 2 {
		ev.AddCounterAtETB(game.CounterPlusOne, 4)
	}
	return nil
}
