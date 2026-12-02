package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Supreme Exemplar — Creature — Elemental {6}{U}, 10/10 (Morningtide, S82 OLD, #5592):
//
//	"Flying
//	 Champion an Elemental (When this enters, sacrifice it unless you exile
//	 another Elemental you control. When this leaves the battlefield, that card
//	 returns to the battlefield.)"
//
// The shared champion helper (CR 702.72) over Elementals; Flying is printed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "bb9ed5c8-0437-4705-9133-9863786e6af8",
		Name:            "Supreme Exemplar",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered:       []game.TriggeredAbility{supremeExemplarChampion.Trigger("Supreme Exemplar")},
	})
}

// supremeExemplarChampion is the champion pick, keyed. An on-disk key: never
// renamed, never reused.
var supremeExemplarChampion = effects.NewChampion("Supreme Exemplar", "Elemental", "choose-cards/s82-old-d061-supreme-exemplar-champion", game.TailRef{})
