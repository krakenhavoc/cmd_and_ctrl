package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Forceful Cultivator — Creature — Snake Shaman {2}{G}{G}, 2/3 (Alchemy:
// Neon Dynasty, S82 GAP7 f098, #6479):
//
//	"This spell costs {2} less to cast if there are no land cards in your
//	 hand.
//	 When Forceful Cultivator enters the battlefield, search your library for
//	 a basic land card, put that card onto the battlefield tapped, then
//	 shuffle."
//
// The discount is a self cost modifier read for the caster as the cost is
// determined (CR 601.2f): the hand the spell is cast from no longer holds the
// spell itself. The search is the usual ramp search, mandatory, with the
// shuffle.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d35954f1-93c6-4574-9dcf-66de69645a16",
		Name:         "Forceful Cultivator",
		Completeness: effects.CompletenessFull,
		SelfCostModifiers: []game.CostModifier{
			effects.CostsLess(2, "This spell costs {2} less to cast if there are no land cards in your hand.",
				func(q game.CostQuery) bool {
					if q.Game == nil {
						return false
					}
					p := q.Game.PlayerByIDForEffect(q.Controller)
					if p == nil {
						return false
					}
					for _, c := range p.Hand.Cards {
						if c.IsLand() {
							return false
						}
					}
					return true
				}),
		},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Forceful Cultivator — search your library for a basic land card, put it onto the battlefield tapped, then shuffle",
				func(g *game.Game, item *game.StackItem) error {
					return effects.SearchLibrary{
						Player:        item.Controller,
						Predicate:     effects.B30IsBasicLandCard,
						Dest:          game.ZoneBattlefield,
						Limit:         1,
						Reveal:        true,
						Shuffle:       true,
						TappedOnEntry: true,
						Reason:        "Forceful Cultivator — a basic land",
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}
