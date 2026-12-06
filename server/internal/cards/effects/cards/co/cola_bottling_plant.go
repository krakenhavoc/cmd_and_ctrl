package cardsco

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Cola Bottling Plant — Plane — Atlanta (Unknown Event playtest, GAP7 seam
// S7-02; S82 GAP7 batch f194, #6479):
//
//	"When you planeswalk here and whenever a land you control enters, bottle
//	 the top card of your library. (Exile it. You may play it this turn.)
//	 Whenever chaos ensues and when you planeswalk away from here, each player
//	 puts each bottled card they own into their graveyard and creates that many
//	 1/1 green Plant creature tokens."
//
// A plane (ADR 0216 slice 4); "you" is the planar controller. "Bottle" is an
// Unknown Event keyword action whose reminder text is its whole rule: exile the
// top card of your library, and you may play it this turn (impulse exile). The
// exile is linked to this plane (CR 607.2a), so "each bottled card" is each card
// still in exile that this plane bottled: one that was played has left exile
// and is no longer bottled, and the cards of every player's, not only the
// planar controller's, are counted by owner. The planeswalk-away half looks back
// at the plane as it left (CR 901.11b), and its link is to that object, not to
// the plane's next appearance (CR 901.7a). Each owner puts their bottled cards
// into their graveyard and creates one Plant for each that arrived.
//
// No simplification.
func init() {
	bottle := effects.WhenYouPlaneswalkToThisAndWheneverALandYouControlEnters("Cola Bottling Plant — bottle the top card of your library",
		func(g *game.Game, item *game.StackItem) error {
			return effects.BottleTopCard(effects.NewContext(g, item))
		})
	pop := effects.WheneverChaosEnsuesOrYouPlaneswalkAwayFromThis("Cola Bottling Plant — each player puts each bottled card they own into their graveyard and creates that many 1/1 green Plant creature tokens",
		func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			ids, owners := effects.BottledCards(ctx)
			for _, id := range ids {
				if err := g.PutCardIntoGraveyardForEffect(id); err != nil {
					return err
				}
			}
			arrived := map[uuid.UUID]int{}
			for i, id := range ids {
				if z := g.FindCardZoneForEffect(id); z != nil && z.Kind == game.ZoneGraveyard {
					arrived[owners[i]]++
				}
			}
			for _, p := range g.Seats {
				if p == nil || arrived[p.ID] == 0 {
					continue
				}
				if err := (effects.CreateToken{Controller: p.ID, Template: effects.TokenCard("1/1 green Plant"), N: arrived[p.ID]}).Apply(ctx); err != nil {
					return err
				}
			}
			return nil
		})
	effects.Register(effects.Spec{
		OracleID:     "95c6b141-5c3b-401d-a7dd-2f1a5967a599",
		Name:         "Cola Bottling Plant",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{bottle, pop},
	})
}
