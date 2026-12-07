package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Rith, the Awakener Avatar — Vanguard (MTGO Vanguard, hand +0, life +6):
//
//	"Whenever a creature you control deals combat damage to a player, you
//	 may pay {5}. If you do, create a 5/5 red Dragon creature token with
//	 flying."
//
// A trigger of a vanguard, working from its owner's command zone (CR 902.7,
// ADR 0232): one trigger for each creature its owner controls that deals
// combat damage to a player (an opponent or themselves), so two creatures
// that hit are two offers and a double strike's second hit is another. The
// payment is asked as the ability resolves (CR 603.5, MayPay), and "if you
// do" is its paid branch. No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "151190db-f481-419f-92ed-f8820c6e63a4",
		Name:         "Rith, the Awakener Avatar",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventDealDamage, rithAvatarCreatureYouControlHitAPlayer,
				"Rith, the Awakener Avatar — you may pay {5}; if you do, create a 5/5 red Dragon creature token with flying",
				func(g *game.Game, item *game.StackItem) error {
					return effects.MayPay{
						Chooser:  item.Controller,
						Cost:     "{5}",
						Question: "Rith, the Awakener Avatar — pay {5} to create a 5/5 red Dragon creature token with flying?",
						Then:     rithAvatarPaid,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

// rithAvatarCreatureYouControlHitAPlayer is "a creature you control deals
// combat damage to a player".
func rithAvatarCreatureYouControlHitAPlayer(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventDealDamage || !ev.Combat || ev.Amount <= 0 || g.PlayerByIDForEffect(ev.Target) == nil {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.Source)
	return ok && c.IsCreature() && c.Controller == source.Controller
}

var rithAvatarPaid = effects.PayUnlessBranches("pay-unless/rith-the-awakener-avatar-dragon",
	func(ctx *effects.Context, _ game.PayUnlessAnswer) error {
		return effects.CreateToken{Template: effects.TokenCard("5/5 red Dragon with flying"), N: 1}.Apply(ctx)
	}, nil)
