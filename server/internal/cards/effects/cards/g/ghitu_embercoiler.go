package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ghitu Embercoiler — Creature — Human Wizard {1}{R}, 2/2 (Alchemy:
// Dominaria United, S82 GAP7 batch f107, #6479):
//
//	"Prowess
//	 At the beginning of your first main phase, you may discard a card. If
//	 you do, seek a card with greater mana value and exile it. Until the end
//	 of your next turn, you may play the exiled card."
//
// The discard is optional. When a card was discarded, one card of the
// library whose mana value is greater than the discarded card's, read in
// the graveyard, is picked by the seek (seek.go, seam S7-03) and exiled
// straight from the library instead of going to the hand, and its
// controller may play it (cast it, or play it if it is a land) until the
// end of their next turn, through the ordinary exile-play permission.
// "First main phase" is the precombat main phase.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "31fe9643-3471-42d0-9097-d114f08687a8",
		Name:            "Ghitu Embercoiler",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"prowess"},
		Triggered: []game.TriggeredAbility{
			effects.AtYourPrecombatMain("Ghitu Embercoiler — you may discard a card; if you do, seek a card with greater mana value and exile it; until the end of your next turn, you may play it",
				func(g *game.Game, item *game.StackItem) error {
					return g.PlayerDiscardsThenKeyedForEffect(game.DiscardPrompt{
						Player:   item.Controller,
						Source:   item.SourceCardID,
						N:        1,
						UpTo:     true,
						Question: "Ghitu Embercoiler — you may discard a card",
					}, ghituEmbercoilerDiscarded, nil)
				}),
		},
	})
}

var ghituEmbercoilerDiscarded = game.RegisterDiscardThen("choose-cards/ghitu-embercoiler-seek-and-exile",
	func(g *game.Game, r game.DiscardsDone) error {
		cards := r.Discarded.Cards()
		if len(cards) == 0 {
			return nil
		}
		discarded, ok := g.LookupCardForEffect(cards[0])
		if !ok {
			return nil
		}
		mv := discarded.ManaValue()
		ctx := effects.KeyedContext(g, r.Player, r.Source)
		for _, id := range effects.SeekPick(ctx, r.Player, func(c game.Card) bool { return c.ManaValue() > mv }, 1) {
			if err := g.ExileCardWithPermissionForEffect(id, game.CastPermission{
				Player:   r.Player,
				Duration: g.UntilEndOfYourNextTurnDuration(r.Player),
			}); err != nil {
				return err
			}
		}
		return nil
	})
