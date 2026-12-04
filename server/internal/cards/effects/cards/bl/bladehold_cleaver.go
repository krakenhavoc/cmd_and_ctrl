package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Bladehold Cleaver — Artifact — Equipment {2}{R}{W} (Alchemy: Phyrexia,
// Arena; S82 gap7 batch f211, #6479):
//
//	"For Mirrodin! (When this Equipment enters, create a 2/2 red Rebel
//	 creature token, then attach this to it.)
//	 Equipped creature gets +2/+2.
//	 Whenever equipped creature dies, draft a card from Bladehold Cleaver's
//	 spellbook.
//	 Equip {3}"
//
// For Mirrodin! is the catalog's keyword trigger (CR 702.163); "equipped
// creature dies" reads the Equipment's attachment as the creature left
// (EquippedCreatureDied, CR 603.10a); the draft is the S7-18 seam
// (spellbooks.go).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "36b86a7c-fcd3-4636-9118-0d07da210fdd",
		Name:         "Bladehold Cleaver",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.PumpAttached(2, 2)},
		Triggered: []game.TriggeredAbility{
			effects.ForMirrodin("Bladehold Cleaver"),
			effects.On(game.EventLTB, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return effects.EquippedCreatureDied(ev, source)
			}, "Bladehold Cleaver — draft a card from Bladehold Cleaver's spellbook",
				effects.Do(effects.DraftFromSpellbook{Book: effects.CheckSpellbook("Bladehold Cleaver")})),
		},
		Activated: []effects.ActivatedAbility{effects.EquipAbility("{3}")},
	})
}
