package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tireless Angler — Creature — Human Rogue {2}{U}, 2/4 (Alchemy:
// Innistrad, Arena; S82 gap7 batch f210, #6479):
//
//	"Whenever an Island or Swamp enters the battlefield under your control,
//	 draft a card from this creature's spellbook."
//
// The trigger is a land entering under its controller's control with the
// Island or Swamp subtype as it enters (either word read through the
// source's text, CR 612.2); the draft is the S7-18 seam (spellbooks.go).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bbcd0ff4-c3bf-462c-8334-da9c1786bdf2",
		Name:         "Tireless Angler",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			// #9829: the filter as data, for the trigger-order check.
			effects.WithEntrySubtypes(effects.On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				c, ok := effects.EnteredUnderYourControl(ev, source, g, false)
				return ok && (c.HasSubtype(source.TextSubtype("Island")) || c.HasSubtype(source.TextSubtype("Swamp")))
			}, "Tireless Angler — draft a card from Tireless Angler's spellbook",
				effects.Do(effects.DraftFromSpellbook{Book: effects.CheckSpellbook("Tireless Angler")})), true, "Island", "Swamp"),
		},
	})
}
