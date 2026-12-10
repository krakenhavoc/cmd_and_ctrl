package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Vexyr, Ich-Tekik's Heir — Legendary Creature — Phyrexian Artificer {G}{W}{U}
// 3/4 (Alchemy: Phyrexia, S82 GAP8 g050, seam S8-30, #6479):
//
//	"Whenever you seek one or more cards, create a 3/3 colorless Phyrexian
//	 Golem artifact creature token.
//	 Golems you control have vigilance."
//
// The seek is game.EventSeek (seek_event.go): one event per seek that found
// at least one card, so "seek two cards" is one trigger and a seek of an
// empty library none. The token is the table's Phyrexian Golem row, and the
// grant is a layer 6 lord over the Golems its controller controls.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b82f236d-76cf-4ec5-8521-a073c16e4176",
		Name:         "Vexyr, Ich-Tekik's Heir",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventSeek, effects.YouSought, "Vexyr, Ich-Tekik's Heir — create a 3/3 Phyrexian Golem",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("3/3 colorless Phyrexian Golem artifact"), N: 1})),
		},
		Static: []game.StaticAbility{
			effects.TribalKeywordGrant(effects.TribeFilter{Tribes: []string{"Golem"}, YoursOnly: true}, "vigilance"),
		},
	})
}
