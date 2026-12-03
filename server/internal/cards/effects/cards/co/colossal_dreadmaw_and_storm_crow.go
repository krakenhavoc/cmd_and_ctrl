package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Colossal Dreadmaw and Storm Crow — Legendary Creature — Dinosaur Bird
// {5}{U}{G}, 7/8 (Unknown Event, S82 gap7 f054, #6479):
//
//	"Flying, trample"
//
// Keywords only; the printed name is the whole name (a legendary creature
// with "and" in it).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "6886e39a-4044-4c33-a94d-8144a6d1e624",
		Name:            "Colossal Dreadmaw and Storm Crow",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "trample"},
	})
}
