package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ishkanah, Broodmother — Legendary Creature — Spider {3}{G}, 3/5 (Alchemy:
// Innistrad, Arena; S82 gap7 batch f210, #6479):
//
//	"Reach
//	 Other Spiders you control get +1/+2.
//	 {1}{B/G}, Exile two cards from your graveyard: Draft a card from
//	 Ishkanah, Broodmother's spellbook."
//
// The anthem is the catalog's tribal anthem (CR 613.4c); the cost exiles
// two cards from its controller's graveyard as it is paid (CR 602.2b);
// the draft is the S7-18 seam (spellbooks.go).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "c9be8101-899a-495c-8130-ccfef072455e",
		Name:            "Ishkanah, Broodmother",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"reach"},
		Static: []game.StaticAbility{
			effects.TribalAnthem(effects.TribeFilter{Tribes: []string{"Spider"}, Others: true, YoursOnly: true}, 1, 2),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{B/G}, Exile two cards from your graveyard: Draft a card from Ishkanah, Broodmother's spellbook.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{1}{B/G}"), effects.ExileFromGraveyard(2, "two cards", nil)),
			Effect:  effects.Do(effects.DraftFromSpellbook{Book: effects.CheckSpellbook("Ishkanah, Broodmother")}),
		}},
	})
}
