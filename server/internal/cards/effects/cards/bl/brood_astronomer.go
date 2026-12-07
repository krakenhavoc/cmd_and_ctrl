package cardsbl

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Brood Astronomer — Creature — Insect Scientist {1}{G}, 2/2 (Alchemy: Edge of
// Eternities, Arena; S82 gap7 batch f209, #6479):
//
//	"When this creature enters, you may sacrifice a land. If you do, draft a
//	 card from the Planets Spellbook and put it onto the battlefield tapped.
//	 {T}: Add one mana of any color. If you control a Planet with twelve or
//	 more charge counters on it, add three mana of any one color instead."
//
// The sacrifice is asked as the trigger resolves (MaySacrificeOne); the draft
// is the S7-18 seam (spellbooks.go), into the battlefield tapped, by the
// controller. The mana ability's output is read as it is paid: one mana of
// any color, or three of any one color while a Planet of yours (a layered
// subtype read) has twelve or more charge counters.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7a56bdd4-f70e-4abf-9cb7-1624be3288ce",
		Name:         "Brood Astronomer",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Brood Astronomer — you may sacrifice a land; if you do, draft a card from the Planets Spellbook and put it onto the battlefield tapped",
				func(g *game.Game, item *game.StackItem) error {
					return effects.MaySacrificeOne(g, item, "Brood Astronomer — sacrifice a land to draft a card from the Planets Spellbook?",
						effects.Land(), false, broodAstronomerDraft)
				}),
		},
		ManaAbilities: []effects.ManaAbility{{
			Cost:           effects.ManaAbilityCost{Tap: true},
			ProducedAmount: effects.ProducedOneColor(broodAstronomerAmount),
			Label:          "{T}: Add one mana of any color. If you control a Planet with twelve or more charge counters on it, add three mana of any one color instead",
		}},
	})
}

func broodAstronomerAmount(g *game.Game, controller, _ uuid.UUID) int {
	if effects.ControlsAPlanetWithChargeCounters(g, controller, 12) {
		return 3
	}
	return 1
}

// broodAstronomerDraft is "if you do, draft a card … onto the battlefield
// tapped", keyed.
var broodAstronomerDraft = effects.RegisterSacrificedOne("prompt-run/brood-astronomer-sacrifice", func(ctx *effects.Context, _ uuid.UUID) error {
	return effects.DraftFromSpellbook{Book: effects.CheckSpellbook("Brood Astronomer"), Zone: game.ZoneBattlefield, Tapped: true}.Apply(ctx)
})
