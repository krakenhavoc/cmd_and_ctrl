package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Leech Medic — Creature — Leech Cleric {3}{W}, 3/4 (Unknown Event, S82
// gap7 f171, #6479):
//
//	"When Leech Medic enters the battlefield, create a Leeches token card
//	 and put it into your hand."
//
// A token card (S7-11, game/token_card.go): a card in the hand, with
// Leeches' printed characteristics from its record (conjurable_cards.go),
// cast like any other Leeches.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1f33dbe2-e1e7-4312-bce3-7863391a3e17",
		Name:         "Leech Medic",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Leech Medic — create a Leeches token card and put it into your hand",
				effects.Do(effects.CheckTokenCards("Leech Medic", effects.CreateTokenCards{Name: "Leeches", N: 1, Zone: game.ZoneHand}))),
		},
	})
}
