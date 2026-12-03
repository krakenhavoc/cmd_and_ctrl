package cardsd

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dalkovan Outrider — Creature — Orc Warrior {1}{B}{R}, 3/4 (Alchemy:
// Tarkir Dragonstorm, S82 GAP7 f131, #6479):
//
//	"Mobilize 2
//	 Whenever you sacrifice a permanent, the topmost creature card in your
//	 library perpetually gets +1/+1."
//
// Mobilize is the shared keyword trigger. The second ability watches
// EventSacrifice for its controller (Ashad's shape, the Outrider itself
// counts) and changes the first creature card from the top of the library,
// the card's own perpetual change (S7-04), so it is bigger when it is drawn.
// A library with no creature card does nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "dcfb1049-f625-4883-8c85-814dc8ad3611",
		Name:         "Dalkovan Outrider",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Mobilize("Dalkovan Outrider", 2),
			effects.On(game.EventSacrifice, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return ev.Kind == game.EventSacrifice && ev.CardID != uuid.Nil && ev.Actor == source.Controller
			}, "Dalkovan Outrider — the topmost creature card in your library perpetually gets +1/+1",
				effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					p := ctx.Game.PlayerByIDForEffect(ctx.Controller())
					if p == nil || p.Library == nil {
						return nil
					}
					for i := len(p.Library.Cards) - 1; i >= 0; i-- {
						if c := p.Library.Cards[i]; c.IsCreature() {
							return effects.PerpetuallyModifyCard(ctx, c.InstanceID, game.ModifyPTMod(1, 1))
						}
					}
					return nil
				}))),
		},
	})
}
