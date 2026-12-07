package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Hinterland Chef — Creature — Human Scout {2}{G}, 3/4 (Alchemy: Innistrad:
// Midnight Hunt, Arena; S82 gap7 batch f210, #6479):
//
//	"When Hinterland Chef enters the battlefield, draft a card from Hinterland
//	 Chef's spellbook. It perpetually becomes a Food artifact in addition to its
//	 other types and perpetually gains "{2}, {T}, Sacrifice this creature: You
//	 gain 3 life.""
//
// The draft is the S7-18 seam (spellbooks.go); its keyed tail records one
// perpetual change (S7-04) of three parts on the drafted card: the Artifact
// type, the Food subtype and the life-gain ability, a bundle this card
// registers (ADR 0093).
//
// No simplification.
const hinterlandChefGrant = "hinterland-chef/food"

func init() {
	const text = "{2}, {T}, Sacrifice this creature: You gain 3 life."
	effects.Register(effects.Spec{
		OracleID:     "b4616040-d450-40c6-b1ca-0fa9ed6a00a7",
		Name:         "Hinterland Chef",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: hinterlandChefGrant,
			Activated: []effects.ActivatedAbility{{
				Label:   text,
				Cost:    effects.Plus(effects.ManaCost("{2}"), effects.TapCost(), effects.SacrificeThis()),
				Purpose: game.Purpose{Answers: game.AnswerValue, LifeGain: 3},
				Effect:  effects.Do(effects.GainLife{Amount: 3}),
			}},
			Text: text,
		}},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Hinterland Chef — draft a card from Hinterland Chef's spellbook; it perpetually becomes a Food artifact and gains \"{2}, {T}, Sacrifice this creature: You gain 3 life.\"",
				effects.Do(effects.DraftFromSpellbook{Book: effects.CheckSpellbook("Hinterland Chef"), ThenTail: hinterlandChefFood})),
		},
	})
}

// hinterlandChefFood is the perpetual change on the drafted card. An on-disk
// key: never renamed, never reused.
var hinterlandChefFood = effects.CardTail("spellbook/hinterland-chef-food", func(ctx *effects.Context, o game.TailOutcome) error {
	for _, id := range o.IDs {
		if err := effects.PerpetuallyModifyCard(ctx, id, game.AddTypesMod("Artifact"), game.AddSubtypesMod("Food"), game.GrantAbilitiesMod(hinterlandChefGrant)); err != nil {
			return err
		}
	}
	return nil
})
