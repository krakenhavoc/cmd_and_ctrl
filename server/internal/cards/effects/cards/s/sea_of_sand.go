package cardss

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sea of Sand — Plane — Rabiah (Planechase Anthology, S82 gap8 g053, S8-32):
//
//	"Players reveal each card they draw.
//	 Whenever a player draws a land card, that player gains 3 life.
//	 Whenever a player draws a nonland card, that player loses 3 life.
//	 Whenever chaos ensues, put target permanent on top of its owner's
//	 library."
//
// A plane (ADR 0216 §6). The reveal is a static, not a trigger: every card
// any player draws is shown to the table as it is drawn (CR 701.20a),
// game.CardDef.RevealsEveryPlayersDraws, read from the command zone while
// the plane is face up (CR 901.7). The draw triggers read the drawn card as
// it is drawn (it is revealed, so its type is public) and change the
// drawer's life, whoever the planar controller is. The chaos ability (CR
// 311.7) is Time Ebb's body.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:                 "edd21d18-98d2-4e3f-8da1-1ba645b8f69c",
		Name:                     "Sea of Sand",
		Completeness:             effects.CompletenessFull,
		RevealsEveryPlayersDraws: true,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventDrawCard, seaOfSandDrew(true), "Sea of Sand — that player gains 3 life", seaOfSandLife(3)),
			effects.On(game.EventDrawCard, seaOfSandDrew(false), "Sea of Sand — that player loses 3 life", seaOfSandLife(-3)),
			effects.Targeting(effects.WheneverChaosEnsues("Sea of Sand — put target permanent on top of its owner's library",
				func(g *game.Game, item *game.StackItem) error {
					return effects.PutTargetOnTopOfOwnersLibrary(item, effects.NewContext(g, item))
				}),
				effects.TargetPermanent("target permanent")),
		},
	})
}

// seaOfSandDrew is "Whenever a player draws a land card" (land) or "a
// nonland card" (!land): any drawer, the card as it was drawn.
func seaOfSandDrew(land bool) effects.When {
	return func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
		c, ok := g.LookupCardForEffect(ev.CardID)
		return ok && ev.Actor != uuid.Nil && c.IsLand() == land
	}
}

// seaOfSandLife changes the drawer's life total by n.
func seaOfSandLife(n int) effects.Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := effects.NewContext(g, item)
		return g.ChangePlayerLifeForEffect(ctx.Source(), ctx.Trigger().Event.Actor, n)
	}
}
