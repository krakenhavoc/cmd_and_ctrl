package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Klement, Life Acolyte — Legendary Creature — Tiefling Cleric {1}{W}{W}, 3/3
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f140, #6479), a specialized
// Klement, Novice Acolyte (S7-07):
//
//	"Lifelink
//	 When this creature specializes, you get a one-time boon with "When you
//	 cast a creature spell, that creature enters with a lifelink counter on
//	 it.""
//
// The boon is EmblemSpec{Boon: true} (ADR 0099 amendment 2026-11-24): its one
// trigger marks the creature spell it watched with a lifelink counter, as
// Tenacious Pup's boon marks its counters, and it is gone once it has triggered.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "2d22d905-2f30-426c-b610-e5579141da10",
		Name:            "Klement, Life Acolyte",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"lifelink"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisSpecializes("Klement, Life Acolyte — you get a one-time boon", effects.Do(effects.CreateEmblem{})),
		},
		Emblem: &effects.EmblemSpec{
			Label:     "Klement, Life Acolyte boon",
			Text:      effects.KlementLifeBoonText,
			Boon:      true,
			Triggered: []game.TriggeredAbility{effects.KlementLifeBoonTrigger()},
		},
	})
}
