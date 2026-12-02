package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Cavalry Master — Creature — Human Knight {2}{W}{W}, 3/3 (Time Spiral, S82
// OLD gap batch d093, #5596):
//
//	"Flanking
//	 Other creatures you control with flanking have flanking."
//
// A layer-6 grant that reads flanking (WithKeywordHave, Sephara's shape), so
// it applies after every effect that gives or takes flanking. Flanking is
// cumulative (CR 702.25b): each creature of yours with flanking gets a second
// instance and a second trigger.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "7083dedd-b246-4fe0-b1ca-00c490ed9c6b",
		Name:            "Cavalry Master",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flanking"},
		Static: []game.StaticAbility{
			effects.WithKeywordHave(effects.OtherCreaturesYouControl, game.KeywordFlanking,
				"Other creatures you control with flanking have flanking.", game.KeywordFlanking),
		},
	})
}
