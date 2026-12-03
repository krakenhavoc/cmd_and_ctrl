package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Resourceful Collector — Creature — Raccoon Druid {1}{R}{G}, 3/3 (Alchemy:
// Bloomburrow, S82 GAP7 f117, #6479):
//
//	"Haste
//	 At the beginning of your end step, a random non-Food permanent card in
//	 your graveyard perpetually becomes a Food artifact in addition to its
//	 other types and gains "{2}, Exile this artifact: You gain 3 life." You
//	 may play that card for as long as it's in your graveyard."
//
// The card is picked at random from your graveyard's permanent cards that
// are not Foods (the keyed pick stream, ADR 0054), and gets one perpetual
// change of three parts (S7-04): the Artifact type, the Food subtype and the
// life-gain ability, a bundle this card registers (ADR 0093). It also gets
// a standing permission to be played from your graveyard for as long as it
// stays there (a land is played, a spell cast, each for its own cost).
//
// No simplification.
const resourcefulCollectorGrant = "resourceful-collector/food"

func init() {
	effects.Register(effects.Spec{
		OracleID:        "508fcd20-b88e-4213-af83-57314861429d",
		Name:            "Resourceful Collector",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"haste"},
		Grants: []effects.AbilityGrant{{
			Key: resourcefulCollectorGrant,
			Activated: []effects.ActivatedAbility{{
				Label:   "{2}, Exile this artifact: You gain 3 life.",
				Cost:    game.AbilityCost{Mana: "{2}", ExileSelf: true},
				Purpose: game.Purpose{Answers: game.AnswerValue, LifeGain: 3},
				Effect:  effects.Do(effects.GainLife{Amount: 3}),
			}},
			Text: "{2}, Exile this artifact: You gain 3 life.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.AtYourEndStep("Resourceful Collector — a random non-Food permanent card in your graveyard perpetually becomes a Food artifact; you may play it for as long as it's in your graveyard",
				effects.Gap7F117CollectorFoodify(resourcefulCollectorGrant)),
		},
	})
}
