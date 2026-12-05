package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Contagion Dispenser — Artifact {2}{G}{U} (Alchemy: Phyrexia, Arena; S82
// gap7 batch f211, #6479):
//
//	"When Contagion Dispenser enters, proliferate.
//	 Whenever you proliferate during your turn, draft a card from Contagion
//	 Dispenser's spellbook. This ability triggers only once each turn."
//
// Proliferate is CR 701.34; "whenever you proliferate" is the catalog's
// one-per-proliferate trigger (WheneverYouProliferate), here only while it
// is its controller's turn, and at most once each turn
// (TriggersOnlyOnceEachTurn); the draft is the S7-18 seam (spellbooks.go).
//
// No simplification.
func init() {
	draft := effects.WheneverYouProliferate("Contagion Dispenser — draft a card from Contagion Dispenser's spellbook",
		effects.Do(effects.DraftFromSpellbook{Book: effects.CheckSpellbook("Contagion Dispenser")}))
	proliferated := draft.AppliesTo
	draft.AppliesTo = func(ev game.Event, source *game.Card, ch game.Characteristic, g *game.Game) bool {
		return proliferated(ev, source, ch, g) && effects.IsYourTurn(g, source.Controller)
	}
	effects.Register(effects.Spec{
		OracleID:     "d66af7be-8d59-4e4a-985a-e6d6ee078587",
		Name:         "Contagion Dispenser",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Contagion Dispenser — proliferate", effects.Do(effects.Proliferate{})),
			effects.TriggersOnlyOnceEachTurn(draft),
		},
	})
}
