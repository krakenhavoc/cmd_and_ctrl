package cardsj

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Know Naught but Fire — Scheme (Archenemy: Nicol Bolas, GAP7 batch f220, seam
// S7-19, #6479):
//
//	"When you set this scheme in motion, it deals damage to each opponent equal
//	 to the number of cards in that player's hand."
//
// The scheme is the source. Each opponent's hand size is read as the ability
// resolves, before any damage is dealt, and the damage to every opponent is
// dealt as one event (CR 120.2); an opponent with an empty hand is dealt none.
//
// No simplification.
func init() {
	const name = "Know Naught but Fire"
	effects.Register(effects.Spec{
		OracleID:     "a0e95a52-5686-4296-b9d3-349d4acf15ea",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion(name+" — damage to each opponent equal to the number of cards in their hand",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					hands := map[uuid.UUID]int{}
					var order []uuid.UUID
					for _, seat := range effects.ApnapLivingSeats(g) {
						if p := g.PlayerByIDForEffect(seat); g.IsOpponent(item.Controller, seat) && p != nil && p.Hand != nil && p.Hand.Size() > 0 {
							hands[seat] = p.Hand.Size()
							order = append(order, seat)
						}
					}
					return g.DamageInstanceForEffect(func() error {
						for _, seat := range order {
							if err := (effects.DealDamage{Source: item.SourceCardID, Target: seat, Amount: hands[seat]}).Apply(ctx); err != nil {
								return err
							}
						}
						return nil
					})
				}),
		},
	})
}
