package cardskr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lorwyn Arena — Plane — Lorwyn (Unknown Event playtest, GAP7 seam S7-02; S82
// GAP7 batch f196, #6479):
//
//	"When you planeswalk here, and at the beginning of your upkeep, clash with
//	 target opponent. (Each clashing player reveals the top card of their library,
//	 then puts that card on their choice of the top or bottom. A player wins if
//	 their card had a greater mana value.)
//	 Whenever you win a clash, draw a card. Then you may cast a spell from your hand
//	 without paying its mana cost.
//	 Whenever chaos ensues, clash with target opponent."
//
// A plane (ADR 0216 slice 4); "you" is the planar controller. Both clash
// abilities target an opponent as they go on the stack and clash with that
// opponent as they resolve (CR 701.30). The win trigger is Marvo's
// (EventClashWon, the winner is its actor), so it fires for any clash the
// controller wins, whoever's ability started it, and it draws and then offers the
// free cast the shared way: the client opens the cast chain at once, timing
// ignored (CR 608.2g), and passing ends the chance.
//
// No simplification.
func init() {
	clash := func(label string) func(*game.Game, *game.StackItem) error {
		return func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			for _, t := range ctx.LegalTargets() {
				if t.Kind == game.TargetPlayer && t.ID != uuid.Nil {
					return effects.Clash{Opponent: t.ID}.Apply(ctx)
				}
			}
			return nil
		}
	}
	opp := func() *game.TargetSpec { return effects.TargetPlayer("target opponent", effects.Opponent()) }
	walk := effects.Targeting(effects.WhenYouPlaneswalkToThisAndAtYourUpkeep("Lorwyn Arena — clash with target opponent", clash("walk")), opp())
	chaos := effects.Targeting(effects.WheneverChaosEnsues("Lorwyn Arena — clash with target opponent", clash("chaos")), opp())
	win := effects.On(game.EventClashWon, effects.YouWonAClash,
		"Lorwyn Arena — draw a card, then you may cast a spell from your hand without paying its mana cost",
		func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			if err := (effects.DrawCards{N: 1}).Apply(ctx); err != nil {
				return err
			}
			effects.OfferFreeHandCast(ctx, ctx.Controller(), lorwynArenaFreeCast, "a spell", effects.AnySpell)
			return nil
		})
	effects.Register(effects.Spec{
		OracleID:     "b1dbb31c-59a0-42a8-b53b-141bffe27769",
		Name:         "Lorwyn Arena",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{walk, win, chaos},
	})
}

// lorwynArenaFreeCast is the offer's keyed continuation (#4246): an on-disk key,
// never renamed, never reused.
var lorwynArenaFreeCast = effects.RegisterFreeHandCastOffer("choose-cards/lorwyn-arena-cast", "Lorwyn Arena")
