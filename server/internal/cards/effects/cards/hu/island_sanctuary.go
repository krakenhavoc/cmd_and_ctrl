package cardshu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Island Sanctuary — Enchantment {1}{W} (Limited Edition Alpha, S82 OLD batch
// 902, #5642):
//
//	"If you would draw a card during your draw step, instead you may skip that
//	 draw. If you do, until your next turn, you can't be attacked except by
//	 creatures with flying and/or islandwalk."
//
// An Optional replacement on the controller's draw in their own draw step
// (CR 614.1b, 614.10): the skip cancels that draw (it is not a draw, CR 614.6)
// and grants every other player a "can't attack you" restriction until the
// controller's next turn (CR 611.2). The grant is player-only (planeswalkers
// are not "you") and lets through any creature that has flying or islandwalk
// as it attacks (CantAttackScope.ExceptKeywords). It binds creatures that
// enter later in the window, as the printed text does. Each draw in the step
// is asked on its own.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7d1769d0-d942-45b3-a31c-2bbe45e68661",
		Name:         "Island Sanctuary",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{{
			Watches: []game.EventKind{game.EventDrawCard},
			AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
				if ev.Kind != game.RepEventDraw || ev.DrawCount <= 0 || src == nil || ev.DrawPlayer != src.Controller {
					return false
				}
				return g.Turn.Step == game.StepDraw && g.Turn.ActiveSeat >= 0 && g.Turn.ActiveSeat < len(g.Seats) &&
					g.Seats[g.Turn.ActiveSeat] != nil && g.Seats[g.Turn.ActiveSeat].ID == src.Controller
			},
			Replace: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) error {
				ev.Cancel()
				for _, p := range g.Seats {
					if p == nil || p.ID == src.Controller {
						continue
					}
					g.GrantCantAttackPlayerUntilYourNextTurnForEffect(p.ID, src.Controller,
						game.CantAttackScope{PlayerOnly: true, ExceptKeywords: "flying islandwalk"},
						"Island Sanctuary — can't be attacked except by creatures with flying and/or islandwalk", src.InstanceID)
				}
				return nil
			},
			Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
				return src.Controller
			},
			Optional: true,
			Label:    "Island Sanctuary — skip your draw",
		}},
	})
}
