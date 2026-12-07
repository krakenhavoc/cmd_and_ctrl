package cardsch

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// City Hall — Plane — Chicago (Unknown Event playtest, S82 GAP8 g046, S8-28,
// #6479):
//
//	"When you planeswalk here, you become the Monarch.
//	 Whenever Chaos ensues, each player may create two tapped treasure
//	 tokens. Each player who does can't attack you during their next turn."
//
// The planeswalk trigger is the ordinary "when you planeswalk to" shape; the
// planar controller becomes the monarch. The chaos ability asks each player
// in turn from the active player (CR 101.4), one question at a time, as
// Zagorka, Mother of Sanctum does; a yes creates two tapped Treasures and
// puts Zagorka's restriction on that player: they can't attack the planar
// controller during their next turn (GrantCantAttackPlayerScopedForEffect,
// PlayerOnly, so a planeswalker or battle of the planar controller may still
// be attacked). The planar controller may take the Treasures too; a player
// can't attack themselves, so nothing is restricted for them. The
// restriction outlives the plane: it is the player's, not the plane's.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "36aac8aa-d6f0-4e53-a280-73b01e040f35",
		Name:         "City Hall",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouPlaneswalkToThis("City Hall — you become the monarch", effects.Do(effects.BecomeTheMonarch{})),
			effects.WheneverChaosEnsues("City Hall — each player may create two tapped Treasure tokens; each who does can't attack you during their next turn",
				func(g *game.Game, item *game.StackItem) error {
					return cityHallAsk(effects.NewContext(g, item), effects.SeatsFromActive(g))
				}),
		},
	})
}

// cityHallAsk asks the first of `players` and carries the rest.
func cityHallAsk(ctx *effects.Context, players []uuid.UUID) error {
	if len(players) == 0 {
		return nil
	}
	return effects.MayChoice{
		Player:   players[0],
		Question: "City Hall — create two tapped Treasure tokens? (you then can't attack the planar controller during your next turn)",
		Then:     cityHallAnswer,
		Carry:    players[1:],
	}.Apply(ctx)
}

// cityHallAnswer is one player's answer, then the next player's. An on-disk
// key: never renamed, never reused. Registered in init because the answer
// asks the next player and so names the key again.
var cityHallAnswer game.ConfirmThen

func init() {
	cityHallAnswer = effects.MayAnswer("confirm/city-hall-treasures", func(ctx *effects.Context, r game.ConfirmAnswer) error {
		if r.Accepted {
			if _, err := ctx.Game.CreateTokensForEffect(r.Chooser, ctx.TextToken(effects.TreasureToken()), 2, game.TokenEntryOptions{Tapped: true}); err != nil {
				return err
			}
			if r.Chooser != ctx.Controller() {
				ctx.Game.GrantCantAttackPlayerScopedForEffect(r.Chooser, ctx.Controller(), game.CantAttackScope{PlayerOnly: true},
					"City Hall — can't attack the planar controller during their next turn", ctx.Item.SourceCardID)
			}
		}
		return cityHallAsk(ctx, r.Carry)
	})
}
