package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Siege Elemental — Creature — Elemental {4}{R}{R}, 6/6 (Mystery Booster 2 playtest, S82 gap7
// batch f042, #6479):
//
//	"Trample
//	 Untapped creatures can't block.
//	 Tapped creatures can block."
//
// Two block rules. The pair rule refuses every untapped blocker, whoever controls it (CR 101.2): the
// one pair check the declaration, the enumerator and the bot all read. AllTappedCanBlock is Masako's
// permission for every player's tapped creatures, read by blockerEligibleLocked, so a tapped creature is
// offered as a blocker (CR 509.1a) and stays tapped.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "8342aa2f-4506-4851-8c19-e59733bb93a1",
		Name:            "Siege Elemental",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		BlockRules: []game.BlockRule{
			{
				Reason: game.BlockReasonCantBlock,
				Label:  "untapped creatures",
				Pair: func(_ *game.Game, _, blocker, _ *game.Card) bool {
					return !blocker.Tapped
				},
			},
			{AllTappedCanBlock: true},
		},
	})
}
