package cardse

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Erratic Explosion — Sorcery {2}{R} (Planechase 2012, S82 OLD gap batch c017,
// #5569):
//
//	"Choose any target. Reveal cards from the top of your library until you
//	 reveal a nonland card. Erratic Explosion deals damage equal to that
//	 card's mana value to that permanent or player. Put the revealed cards on
//	 the bottom of your library in any order."
//
// Explosive Revelation's reveal and damage (a token is never the hit; the
// mana value is read while the card is still in the library), but every
// revealed card, the nonland one included, goes to the bottom in the order the
// player chooses. A library with no nonland card reveals itself whole, deals
// nothing and goes to the bottom. A target that is no longer legal takes no
// damage (CR 608.2b) but the cards are still revealed and put away.
//
// No simplification.
func init() {
	const name = "Erratic Explosion"
	effects.Register(effects.Spec{
		OracleID:     "8e560a3a-c81b-43b3-b622-5c66ef655647",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetAny(),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			player := ctx.Controller()
			run, hit := effects.RevealUntil(ctx, player, func(c game.Card) bool { return !c.IsLand() }, name)
			if hit != uuid.Nil {
				if c, ok := ctx.Game.LookupCardForEffect(hit); ok {
					if targets := ctx.LegalTargets(); len(targets) > 0 {
						if err := (effects.DealDamage{Source: ctx.Source(), Target: targets[0].ID, Amount: c.ManaValue()}).Apply(ctx); err != nil {
							return err
						}
					}
				}
			}
			return effects.TakeFromLibraryToHand{
				Player: player,
				Cards:  run,
				Match:  func(_ *game.Game, _ uuid.UUID, _ game.Card) bool { return false },
				All:    true,
				Label:  name + " — the revealed cards go to the bottom of your library",
				Key:    effects.TakeRestBottomAny,
			}.Apply(ctx)
		},
	})
}
