package cardslu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Memnarchitect — Creature — Vedalken Artificer {1}{U}, 1/4 (Unknown Event
// playtest, gap7 f063, #6479):
//
//	"Spells you cast have affinity for artifact creatures that weren't originally
//	 artifact creatures. (They cost {1} less to cast for each artifact creature you
//	 control that wasn't originally an artifact creature.)
//	 {1}{U}{U}: Target permanent becomes an artifact in addition to its other types."
//
// Witherbloom, the Balancer's grant of affinity to your spells: a battlefield cost
// modifier counting the permanents you control that are artifact creatures now
// (through the layers) and whose PRINTED type line does not say both (CR 108.3,
// ignoring continuous effects, so an animated Vehicle, a creature made an artifact
// and an artifact creature token's own types are judged on what they were
// printed as; a token's own type line is what it was originally). The reduction is generic mana only (CR 601.2f). The second
// ability is a permanent layer-4 add (CR 611.2a, no duration printed) pinned to
// the object it was put on.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "87d325ef-9274-466d-aa87-3bd4e7f6cc1f",
		Name:         "Memnarchitect",
		Completeness: effects.CompletenessFull,
		CostModifiers: []game.CostModifier{
			effects.CostsLessEach(effects.PermanentsYouControl(func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
				eff := c.Effective()
				if !effects.HasFold(eff.Types, "Artifact") || !effects.HasFold(eff.Types, "Creature") {
					return false
				}
				return !(c.PrintedIsArtifact() && c.PrintedIsCreature())
			}),
				"Spells you cast have affinity for artifact creatures that weren't originally artifact creatures.",
				effects.YourSpell()),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{U}{U}: Target permanent becomes an artifact in addition to its other types.",
			Cost:    effects.ManaCost("{1}{U}{U}"),
			Targets: effects.TargetPermanent("target permanent"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				t, ok := effects.FirstLegalTarget(ctx)
				if !ok || t.Kind != game.TargetCard {
					return nil
				}
				return effects.ScopedEffectFor{
					Target:   t.ID,
					Mods:     []game.Mod{game.AddTypesMod("Artifact")},
					Duration: game.IndefiniteDuration(),
					Label:    "Memnarchitect — becomes an artifact in addition to its other types",
				}.Apply(ctx)
			},
		}},
	})
}
