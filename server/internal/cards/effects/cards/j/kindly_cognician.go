package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Kindly Cognician — Artifact Creature — Cyborg Artificer {1}{U}, 1/3
// (Unstable, S82 GAP7 f147, #6479):
//
//	"Spells you cast that refer to artifacts or Contraptions in their rules
//	 text cost {1} less to cast."
//
// A spell refers to them when its printed rules text uses either word
// (game.RefersToArtifactsOrContraptions, stamped by the deck importer from
// the card's text without its reminder text and its own name); the type
// line is not rules text, so an artifact spell that never says "artifact"
// is not discounted.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6c9dd5f8-5dfe-49a6-a522-9acf2a73c227",
		Name:         "Kindly Cognician",
		Completeness: effects.CompletenessFull,
		CostModifiers: []game.CostModifier{
			effects.CostsLess(1, "Spells you cast that refer to artifacts or Contraptions in their rules text cost {1} less to cast.",
				effects.YourSpell(), effects.SpellRefersToArtifactsOrContraptions()),
		},
	})
}
