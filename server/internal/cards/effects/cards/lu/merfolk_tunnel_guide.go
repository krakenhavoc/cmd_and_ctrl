package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Merfolk Tunnel-Guide — Creature — Merfolk Wizard {G}{U}, 2/2 (Alchemy:
// Lost Caverns of Ixalan, S82 GAP7 f096, #6479):
//
//	"When Merfolk Tunnel-Guide enters, you get a three-time boon with
//	 "Whenever one or more Merfolk enter under your control, target Merfolk
//	 creature you control explores.""
//
// A three-time boon is a boon whose one trigger triggers three times and is
// gone after the third (EmblemSpec.BoonTimes, TriggeredAbility.OnlyTimes).
// The trigger is a batched one (CR 603.2c): one trigger for the Merfolk that
// enter together, with the target chosen as it goes on the stack from the
// Merfolk creatures its controller controls (the entering ones included), who
// explores (CR 701.44) if it is still legal. The Tunnel-Guide's own entry
// gives the boon, which is not yet there to see its own entry.
//
// No simplification.
func init() {
	merfolkEntered := func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		c, ok := effects.EnteredUnderYourControl(ev, source, g, false)
		return ok && c.HasSubtype(source.TextSubtype("Merfolk"))
	}
	effects.Register(effects.Spec{
		OracleID:     "2e9d7858-823e-42af-bd92-18216ed35393",
		Name:         "Merfolk Tunnel-Guide",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Merfolk Tunnel-Guide — you get a three-time boon", effects.Do(effects.CreateEmblem{})),
		},
		Emblem: &effects.EmblemSpec{
			Label:     "Merfolk Tunnel-Guide boon",
			Text:      "Whenever one or more Merfolk enter under your control, target Merfolk creature you control explores.",
			Boon:      true,
			BoonTimes: 3,
			Triggered: []game.TriggeredAbility{
				// #9829: the filter as data, for the trigger-order check.
				effects.WithEntrySubtypes(effects.OncePerBatch(effects.Targeting(
					effects.On(game.EventETB, merfolkEntered,
						"Merfolk Tunnel-Guide boon — target Merfolk creature you control explores", effects.TargetCreatureYouControlExplores),
					effects.TargetCreature("target Merfolk creature you control", effects.YouControl(), effects.OfSubtype("Merfolk")))), true, "Merfolk"),
			},
		},
	})
}
