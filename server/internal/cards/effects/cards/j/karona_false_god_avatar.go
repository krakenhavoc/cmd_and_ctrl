package cardsj

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Karona, False God Avatar — Vanguard (MTGO Vanguard, hand -1, life +8):
//
//	"At the beginning of your upkeep, exchange control of a permanent you
//	 control chosen at random and a permanent target opponent controls
//	 chosen at random."
//
// A triggered ability of a vanguard (CR 902.7, ADR 0232). Each permanent
// is drawn from the keyed pick stream as the ability resolves; the
// exchange is all or nothing (CR 701.12a) and does nothing when either
// player has no permanent. No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "83f800e5-c168-4fb5-b03d-5bef5d0d0ee6",
		Name:         "Karona, False God Avatar",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.AtYourUpkeep("Karona, False God Avatar — exchange control of a permanent you control chosen at random and a permanent target opponent controls chosen at random",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					t, ok := effects.FirstLegalTarget(ctx)
					if !ok || t.Kind != game.TargetPlayer {
						return nil
					}
					var mine, theirs []uuid.UUID
					for _, c := range g.BattlefieldCardsForEffect() {
						switch c.Controller {
						case item.Controller:
							mine = append(mine, c.InstanceID)
						case t.ID:
							theirs = append(theirs, c.InstanceID)
						}
					}
					if len(mine) == 0 || len(theirs) == 0 {
						return nil
					}
					a := g.ChooseAtRandomForEffect(effects.RandomDraw(ctx), mine, 1)
					b := g.ChooseAtRandomForEffect(effects.RandomDraw(ctx), theirs, 1)
					if len(a) == 0 || len(b) == 0 {
						return nil
					}
					return effects.ExchangeControl{A: a[0], B: b[0], Label: "Karona, False God Avatar — exchange control"}.Apply(ctx)
				}),
				effects.TargetPlayer("target opponent", effects.Opponent())),
		},
	})
}
