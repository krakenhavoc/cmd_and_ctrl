package cardssh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sly Spy — Creature — Human Spy {2}{B}, 2/2 (Unstable, S82 gap7 f082, #6479):
//
//	"Whenever this creature deals combat damage to a player, that player
//	 reveals the top card of their library. Put that card into your hand and
//	 you lose life equal to its mana value."
//
// The damaged player reveals their own top card (everyone sees it). The
// mana value is read as it is revealed, before the move (CR 202.3e makes it
// the same in either zone), the way Yuriko's flip reads it. "Put that card
// into your hand" is the engine's put-into-hand (BounceToHand), done after the
// life is lost so that a prompt the move opens never holds the life back: a card goes
// to its OWNER's hand (CR 400.3), so a card taken from another player's
// library lands in that player's hand, and you still lose the life, which is
// an instruction of its own and not gated on the move. An empty library
// reveals nothing and costs nothing.
//
// No simplification.
func init() {
	const label = "Sly Spy — that player reveals the top card of their library; put it into your hand and you lose life equal to its mana value"
	effects.Register(effects.Spec{
		OracleID:     "965e8e6a-f503-4208-bb0a-03905841b26f",
		Name:         "Sly Spy",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisDealsCombatDamageToAPlayer(label, func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				victim := item.Trigger.Event.Target
				if g.PlayerByIDForEffect(victim) == nil {
					return nil
				}
				var revealed []uuid.UUID
				if err := (effects.RevealTopOfLibrary{Player: victim, N: 1, Reason: "Sly Spy — reveal the top card of your library", Revealed: &revealed}).Apply(ctx); err != nil {
					return err
				}
				if len(revealed) == 0 {
					return nil
				}
				loss := 0
				if c, ok := g.LookupCardForEffect(revealed[0]); ok {
					loss = c.ManaValue()
				}
				if loss > 0 {
					if err := g.ChangePlayerLifeForEffect(ctx.Source(), ctx.Controller(), -loss); err != nil {
						return err
					}
				}
				return effects.BounceToHand{Target: revealed[0]}.Apply(ctx)
			}),
		},
	})
}
