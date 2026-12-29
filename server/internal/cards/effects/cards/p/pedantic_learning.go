package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Pedantic Learning — Enchantment {U}{U} (Odyssey, S82 gap batch d018, #5613):
//
//	"Whenever a land card is put into your graveyard from your library, you may
//	 pay {1}. If you do, draw a card."
//
// One trigger per land card that goes library to graveyard (a mill or any other
// move, as Narcomoeba's trigger reads it), for the card's owner as "your". The
// payment is made as it resolves (CR 118.12); an unaffordable one is a decline.
func init() {
	const label = "Pedantic Learning — you may pay {1}. If you do, draw a card"
	effects.Register(effects.Spec{
		OracleID:     "194c0ace-4c5d-4698-a924-901bdef99a5f",
		Name:         "Pedantic Learning",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.GraveyardMovesOnly(effects.OnAny([]game.EventKind{game.EventMill, game.EventZoneMove}, effects.LandCardMilledFromYourLibrary, label,
				func(g *game.Game, item *game.StackItem) error {
					return effects.MayPay{
						Chooser:  item.Controller,
						Cost:     "{1}",
						Question: "Pedantic Learning — pay {1} to draw a card?",
						Then:     pedanticLearningPaid,
					}.Apply(effects.NewContext(g, item))
				})),
		},
	})
}

var pedanticLearningPaid = effects.PayUnlessBranches("pay-unless/old-d018-pedantic-learning-draw",
	func(ctx *effects.Context, _ game.PayUnlessAnswer) error { return effects.DrawCards{N: 1}.Apply(ctx) }, nil)
