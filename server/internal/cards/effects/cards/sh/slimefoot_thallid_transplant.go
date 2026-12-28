package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Slimefoot, Thallid Transplant — Legendary Creature — Fungus {B}{G}, 2/2
// (Alchemy: Dominaria United, Arena; S82 gap7 batch f208, #6479):
//
//	"Whenever a Swamp or Forest enters under your control, draft a card from
//	 Slimefoot, Thallid Transplant's spellbook."
//
// The trigger is a land entering under its controller's control with the
// Swamp or Forest subtype as it enters (either word read through the
// source's text, CR 612.2); the draft is the S7-18 seam (spellbooks.go).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "71186adb-cb2a-489d-aef8-b4e60942b9fe",
		Name:         "Slimefoot, Thallid Transplant",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			// #9829: the filter as data, for the trigger-order check.
			effects.WithEntrySubtypes(effects.On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				c, ok := effects.EnteredUnderYourControl(ev, source, g, false)
				return ok && (c.HasSubtype(source.TextSubtype("Swamp")) || c.HasSubtype(source.TextSubtype("Forest")))
			}, "Slimefoot, Thallid Transplant — draft a card from Slimefoot, Thallid Transplant's spellbook",
				effects.Do(effects.DraftFromSpellbook{Book: effects.CheckSpellbook("Slimefoot, Thallid Transplant")})), true, "Swamp", "Forest"),
		},
	})
}
