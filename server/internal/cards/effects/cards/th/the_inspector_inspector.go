package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Inspector Inspector — {2}{W} Legendary Creature — Human Detective 1/2
// (Unknown Event, GAP8 batch g011, #6479):
//
//	"Other creatures you control enter the battlefield as a copy of Thraben
//	 Inspector. (They're 1/2s with "When this creature enters the
//	 battlefield, investigate".)
//	 {2}, Sacrifice The Inspector Inspector: Draw a card."
//
// The first ability is Essence of the Wild's replacement (CR 614.1c) with a
// card that is not in the game as the original: each other creature entering
// under the Inspector Inspector's controller, read as it would enter
// (CR 614.12), enters wearing the copiable values of the catalog's Thraben
// Inspector (CR 707.2, 707.13, seam S8-03), so it is a Thraben Inspector and
// its enters trigger investigates. A creature that would enter as a copy of
// something else (a Clone's choice) and this replacement are ordered by its
// controller (CR 616.1). The second is a plain sacrifice-and-draw.
// No simplification.
const theInspectorInspectorThraben = "caa02547-66e3-4e27-a2d3-5e94f3e7a069"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "73d4f654-ecb3-4c8a-abcf-376fc8526cb1",
		Name:         "The Inspector Inspector",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{{
			Label:        "Other creatures you control enter the battlefield as a copy of Thraben Inspector.",
			Watches:      []game.EventKind{game.EventZoneMove},
			EntersAsCopy: true, // CR 616.1c (#8182)
			AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
				if src == nil || ev.CardID == src.InstanceID || !ev.EnteringAsCreatureForEffect(g) {
					return false
				}
				entering, ok := g.LookupCardForEffect(ev.CardID)
				if !ok || entering.Controller != src.Controller {
					return false
				}
				_, ok = game.CatalogTemplateForEffect(theInspectorInspectorThraben)
				return ok
			},
			Replace: func(ev *game.ReplacementEvent, g *game.Game, _ *game.Card) error {
				t, ok := game.CatalogTemplateForEffect(theInspectorInspectorThraben)
				if ok {
					ev.EnterAsCopyOfValuesForEffect(g, game.SingleFacedCopiableValuesOf(t))
				}
				return nil
			},
			Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
				return src.Controller
			},
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}, Sacrifice The Inspector Inspector: Draw a card.",
			Purpose: game.Purpose{Draws: 1, Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{2}"), effects.SacrificeThis()),
			Effect:  effects.Do(effects.DrawCards{N: 1}),
		}},
	})
}
