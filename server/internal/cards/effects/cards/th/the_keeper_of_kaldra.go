package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Keeper of Kaldra — {1}{R}{W} Legendary Creature — Human Warrior 3/3
// (Unknown Event playtest, GAP9 batch h012, seam S9-05, #6479):
//
//	"When The Keeper of Kaldra enters the battlefield, if it's the first
//	 time this ability has resolved this game, add Helm of Kaldra, Shield
//	 of Kaldra, and Sword of Kaldra as your companions. (You can pay {3} to
//	 put one into your hand from outside the game, once each. Use tokens to
//	 represent those cards.)
//	 Creatures you control named Kaldra have hexproof."
//
// The enters trigger has an intervening "if" (CR 603.4), checked as it
// triggers and as it resolves: this card's ability has not resolved yet
// this game (game.ResolvedThisGameForEffect, keyed by the physical card,
// since "this game" outlives the object). Resolving, it adds the three
// Equipment from the card database (the owner's Q2 a) as its controller's
// companions outside the game (game/companions_added.go, seam S9-05); each
// then offers the companion special action on its own: pay {3}, put it
// into your hand, in your main phase with an empty stack, once each
// (CR 116.2g, 702.139a). The static grants hexproof to each creature its
// controller controls named Kaldra (the Kaldra token the three Equipment
// make). No simplification.
func init() {
	const name = "The Keeper of Kaldra"
	const label = name + " — add Helm of Kaldra, Shield of Kaldra, and Sword of Kaldra as your companions"
	notYet := func(g *game.Game, source *game.Card) bool {
		return source != nil && !g.ResolvedThisGameForEffect(source.InstanceID, label)
	}
	enters := effects.WhenThisEnters(label, func(g *game.Game, item *game.StackItem) error {
		ctx := effects.NewContext(g, item)
		g.NoteResolvedThisGameForEffect(item.SourceCardID, label)
		g.AddCompanionsFromOutsideForEffect(ctx.Controller(), []string{"Helm of Kaldra", "Shield of Kaldra", "Sword of Kaldra"})
		return nil
	})
	when := enters.AppliesTo
	enters.AppliesTo = func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
		return notYet(g, source) && (when == nil || when(ev, source, lki, g))
	}
	enters = effects.InterveningIf(effects.CondBoard{Name: "this ability has not resolved this game", Test: func(ctx *effects.Context) bool {
		return !ctx.Game.ResolvedThisGameForEffect(ctx.Item.SourceCardID, label)
	}}, enters)
	hexproof := effects.KeywordGrant(func(target *game.Card, _ *game.Game, source *game.Card) bool {
		return target.Controller == source.Controller && target.IsCreature() && game.PermanentHasName(*target, "Kaldra")
	}, "hexproof")
	hexproof.Label = "Creatures you control named Kaldra have hexproof."
	effects.Register(effects.Spec{
		OracleID:     "f337f906-50d8-4367-a761-df6282045722",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{enters},
		Static:       []game.StaticAbility{hexproof},
	})
}
