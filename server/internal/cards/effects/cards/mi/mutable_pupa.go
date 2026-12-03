package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mutable Pupa — Creature — Insect {G}, 1/1 (Alchemy: Edge of Eternities, S82
// GAP7 f123, #6479):
//
//	"Evolve
//	 Whenever another creature you control enters, this creature perpetually
//	 gains flying if that creature has flying. The same is true for first
//	 strike, double strike, deathtouch, haste, hexproof, indestructible,
//	 lifelink, menace, reach, trample, and vigilance."
//
// Evolve is the engine's keyword and its own trigger. The second ability is
// one trigger for each entering creature: for each of the twelve listed
// keywords that the creature has as the trigger resolves (read through the
// layered view, CR 603.10a for a creature that has left), this card
// perpetually gains it (S7-04, Card.PerpetualKeywords).
//
// No simplification.
func init() {
	const label = "Mutable Pupa — perpetually gains each listed keyword that creature has"
	trig := effects.On(game.EventETB, effects.Gap7F123AnotherCreatureYouControlEnters, label, func(g *game.Game, item *game.StackItem) error { return effects.Gap7F123PupaCopyKeywords(g, item) })
	trig.Build = effects.Gap7F123EnteredObject(label)
	effects.Register(effects.Spec{
		OracleID:        "508be2d9-c896-4cbf-b574-2896769d7987",
		Name:            "Mutable Pupa",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordEvolve},
		Triggered:       []game.TriggeredAbility{trig},
	})
}
