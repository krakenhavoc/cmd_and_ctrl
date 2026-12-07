package cardsfl

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Fractured Realities — Phenomenon (Unknown Event playtest, S82 GAP8 seam
// S8-07, #6479):
//
//	"When you encounter this phenomenon, reveal cards from the top of your
//	 planar deck until you reveal two plane cards. Simultaneously
//	 planeswalk to both of them. Put all other cards revealed this way on
//	 the bottom of your planar deck in a random order. For each of those
//	 planes, if a triggered ability of that plane triggers, that ability
//	 triggers an additional time. (This includes abilities that trigger
//	 when you planeswalk there.)"
//
// A phenomenon (ADR 0216 slice 5). Spatial Merging's reveal and
// simultaneous planeswalk, with each of the two planes marked before it is
// turned face up (game.PlaneswalkToRevealedTriggeringTwiceForEffect), so
// every triggered ability of that plane object, its "when you planeswalk
// to" ones included, triggers one more time (CR 603.2d); the mark ends
// with the object as it is planeswalked away from (CR 901.7a). The other
// revealed cards go to the bottom in an order drawn from the planar
// stream.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e7816393-1a8a-4116-8f69-3cb745a49108",
		Name:         "Fractured Realities",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouEncounterThis("Fractured Realities — reveal until two planes and planeswalk to both; their triggered abilities trigger an additional time",
				func(g *game.Game, item *game.StackItem) error {
					revealed := g.RevealPlanarCardsUntilPlanesForEffect(item.Controller, 2)
					var planes, others []uuid.UUID
					for _, id := range revealed {
						c, ok := g.PlanarDeckCardForEffect(id)
						if !ok {
							continue
						}
						if game.IsPhenomenonCard(&c) {
							others = append(others, id)
						} else {
							planes = append(planes, id)
						}
					}
					g.PlaneswalkToRevealedTriggeringTwiceForEffect(item.Controller, planes)
					g.PutPlanarCardOnTopRestBottomRandomForEffect(uuid.Nil, others)
					return nil
				}),
		},
	})
}
