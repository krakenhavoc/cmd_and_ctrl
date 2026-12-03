package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Knight of the Widget — Artifact Creature — Cyborg Knight {2}{W}, */*
// (Unstable, S82 gap7 f169, #6479):
//
//	"Vigilance
//	 Knight of the Widget's power and toughness are each equal to the number of
//	 Order of the Widget watermarks among permanents you control."
//
// A characteristic-defining ability (CR 604.3, CR 613.4a): each permanent you
// control whose printing has the Order of the Widget watermark
// (game.PrintedFacts.Watermark "orderofthewidget", S7-10) is one watermark, the
// Knight itself included, counted live in layer 7a. A token or a copy has no
// printing and no watermark.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "2bd08110-ece1-4d64-a8bf-ce0d3332290e",
		Name:            "Knight of the Widget",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"vigilance"},
		Static: []game.StaticAbility{
			effects.F169PowerAndToughnessEqualToWatermarksAmongPermanentsYouControl("Knight of the Widget", "Order of the Widget", "orderofthewidget"),
		},
	})
}
