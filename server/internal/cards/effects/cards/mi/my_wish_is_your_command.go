package cardsmi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// My Wish Is Your Command — Scheme (Archenemy: Nicol Bolas, GAP7 batch f220,
// seam S7-19, #6479):
//
//	"When you set this scheme in motion, each opponent reveals their hand. You
//	 may choose a noncreature, nonland card revealed this way and cast it
//	 without paying its mana cost."
//
// Every opponent's hand is revealed to the table as the ability resolves. Of the
// cards revealed this way the noncreature, nonland ones are offered to the
// archenemy in one prompt (Extract Brain's cast out of another player's hand):
// they may cast one for {0} during the resolution (CR 608.2g), choosing its
// targets, modes and X as for any cast, or decline and leave them all in hand.
//
// No simplification.
func init() {
	const name = "My Wish Is Your Command"
	effects.Register(effects.Spec{
		OracleID:     "67a28689-0a54-4139-9146-0f1eb3bddc6e",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion(name+" — each opponent reveals their hand; you may cast a noncreature, nonland card revealed this way without paying its mana cost",
				func(g *game.Game, item *game.StackItem) error {
					var revealed []uuid.UUID
					for _, seat := range effects.ApnapLivingSeats(g) {
						if !g.IsOpponent(item.Controller, seat) {
							continue
						}
						hand := effects.AllHandCardIDs(g, seat)
						g.RevealForEffect(game.RevealSpec{Player: seat, Source: item.SourceCardID, Reason: name + " — reveal your hand", Cards: hand})
						for _, id := range hand {
							if c, ok := g.LookupCardForEffect(id); ok && !c.IsCreature() && !c.IsLand() {
								revealed = append(revealed, id)
							}
						}
					}
					perm := g.FreeCastFromHandPermission(item.Controller, item.SourceCardID, name)
					candidates := effects.FreeCastCandidates(g, &perm, revealed)
					if len(candidates) == 0 {
						return nil
					}
					g.OfferResolutionCastForEffect(game.ResolutionCastOffer{
						Chooser:      item.Controller,
						Source:       item.SourceCardID,
						Reason:       name,
						Cards:        candidates,
						Permission:   &perm,
						Keyword:      game.MayCastKeywordFreeCast,
						AcceptLabel:  "Cast it free",
						DeclineLabel: "Leave it in their hand",
					})
					return nil
				}),
		},
	})
}
