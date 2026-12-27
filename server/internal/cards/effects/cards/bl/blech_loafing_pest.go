package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Blech, Loafing Pest — Legendary Creature — Pest {1}{B}{G}, 3/4 (Secrets
// of Strixhaven, #4456):
//
//	"Whenever you gain life, put a +1/+1 counter on each Pest, Bat,
//	 Insect, Snake, and Spider you control."
//
// One trigger per life-gain event. The set is read as the ability
// resolves: every permanent you control with any of the five subtypes,
// Blech included (it is a Pest), each given one counter as one placement.
// The subtypes are read off the permanents as they are now, so a
// changeling counts, and the five words are read through Blech's text
// (CR 612.2), so a text change that swaps one of them swaps what is
// counted.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c1bdd361-c7f2-4aa2-8d07-b582775551ff",
		Name:         "Blech, Loafing Pest",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouGainLife("Blech, Loafing Pest — a +1/+1 counter on each Pest, Bat, Insect, Snake, and Spider you control",
				effects.Do(effects.CounterOnEachOfTypesYouControl{Subtypes: []string{"Pest", "Bat", "Insect", "Snake", "Spider"}})),
		},
	})
}
