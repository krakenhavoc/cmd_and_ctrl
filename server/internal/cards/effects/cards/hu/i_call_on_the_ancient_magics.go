package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// I Call on the Ancient Magics — Scheme (Archenemy: Nicol Bolas, GAP7 batch
// f219, seam S7-19, #6479):
//
//	"When you set this scheme in motion, each other player searches their
//	 library for a card, reveals it, and puts it into their hand. Then you
//	 search your library for two cards and put them into your hand. Each
//	 player shuffles."
//
// Each other player, in APNAP order, searches their own library for any card
// (an unconditional search must find it, CR 701.23d), reveals it and puts it
// into their hand; then the archenemy searches for two cards (not revealed).
// Every search ends with its library's shuffle, so each player shuffles once.
//
// No simplification.
func init() {
	const name = "I Call on the Ancient Magics"
	effects.Register(effects.Spec{
		OracleID:     "f76d3e08-1697-4f64-937f-d90fe0fdb056",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tutors: 2},
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion(name+" — each other player searches for a card and reveals it; you search for two cards; each player shuffles",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, seat := range effects.ApnapLivingSeats(g) {
						if seat == item.Controller {
							continue
						}
						if err := (effects.SearchLibrary{
							Player: seat, Dest: game.ZoneHand, Limit: 1, Reveal: true, Shuffle: true,
							Source: item.SourceCardID, Reason: name + " — search your library for a card, reveal it, and put it into your hand",
						}).Apply(ctx); err != nil {
							return err
						}
					}
					return effects.SearchLibrary{
						Player: item.Controller, Dest: game.ZoneHand, Limit: 2, Shuffle: true,
						Source: item.SourceCardID, Reason: name + " — search your library for two cards and put them into your hand",
					}.Apply(ctx)
				}),
		},
	})
}
