package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Thought-String Analyst — Creature — Human Wizard {U}{B}, 2/2 (Alchemy:
// Murders at Karlov Manor, S82 GAP7 f098, #6479):
//
//	"At the beginning of your upkeep, exile the top card of target opponent's
//	 library face down. You lose life equal to its mana value. You may look at
//	 and play that card for as long as it remains exiled, and mana of any type
//	 can be spent to cast that spell."
//
// The target opponent is chosen as the trigger goes on the stack (CR 603.3d).
// The card is exiled face down with a play permission for the controller that
// lasts while it stays exiled (Gonti's shape: a land may be played, a spell
// cast with mana of any type, and the holder may look at it). The life lost is
// the card's own mana value, read off the top card before it is turned over
// to exile ({X} counts 0 outside the stack, CR 202.3e); an empty library
// exiles nothing and costs nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d23f3868-657d-4cbc-b7cf-4d77f0f2c642",
		Name:         "Thought-String Analyst",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.AtYourUpkeep("Thought-String Analyst — exile the top card of target opponent's library face down; you lose life equal to its mana value; you may play it, spending mana as any type",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					victim, ok := effects.FirstLegalPlayerTarget(ctx)
					if !ok {
						return nil
					}
					p := g.PlayerByIDForEffect(victim)
					if p == nil {
						return nil
					}
					top, err := p.Library.Top()
					if err != nil {
						return nil
					}
					mv := top.ManaValue()
					if err := (effects.ExileTopWithPermission{
						From: victim, GrantTo: item.Controller, N: 1,
						FaceDown: true, WhileExiled: true, AnyType: true,
					}).Apply(ctx); err != nil {
						return err
					}
					return g.ChangePlayerLifeForEffect(item.SourceCardID, item.Controller, -mv)
				}), effects.TargetPlayer("target opponent", effects.Opponent())),
		},
	})
}
