package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The River Warlock — Legendary Creature {1}{B}{R}{G} 1/1 (Unknown
// Event, S8-21):
//
//	"During your turn, The River Warlock has flying, lifelink, and
//	 indestructible.
//	 Whenever The River Warlock attacks, you and defending player each
//	 draw a card, then discard a card. If you discarded a card with equal
//	 or greater mana value than the card that player discarded, look at
//	 their hand. Exile a nonland card from it until The River Warlock
//	 leaves the battlefield."
//
// The keywords are three self-grants that read the turn
// (ThisHasDuringYourTurn). The attack trigger draws for its controller
// and then for the defending player, then asks both to discard a card,
// controller first (CR 101.4), as one keyed run, and compares the mana
// values of what really left each hand (CR 202.3). Only when both
// discarded and the controller's is at least as high does the controller
// look at the defender's hand (only they learn it) and choose a nonland
// card from it; it is exiled linked to the Warlock and returns to its
// owner's hand when the Warlock leaves the battlefield (CR 610.3,
// ExiledUntilSourceLeavesToHand).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5c15e4dd-6529-43aa-a58c-31ea8dd83ae9",
		Name:         "The River Warlock",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.ThisHasDuringYourTurn("flying"),
			effects.ThisHasDuringYourTurn("lifelink"),
			effects.ThisHasDuringYourTurn("indestructible"),
		},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventAttack, effects.ThisAttacked,
				"The River Warlock — you and defending player each draw a card, then discard a card; if yours has equal or greater mana value, exile a nonland card from their hand until it leaves",
				theRiverWarlockAttacks),
		},
	})
}

func theRiverWarlockAttacks(g *game.Game, item *game.StackItem) error {
	defender := g.DefendingPlayerForAttackForEffect(item.Trigger.Event.Target)
	if defender == uuid.Nil || g.PlayerByIDForEffect(defender) == nil {
		return nil
	}
	ctx := effects.NewContext(g, item)
	you := ctx.Controller()
	if err := (effects.DrawCards{Player: you, N: 1}).Apply(ctx); err != nil {
		return err
	}
	if err := (effects.DrawCards{Player: defender, N: 1}).Apply(ctx); err != nil {
		return err
	}
	return g.PlayersDiscardThenKeyedForEffect([]uuid.UUID{you, defender},
		game.DiscardPrompt{Source: ctx.Source(), N: 1},
		theRiverWarlockDiscarded, []uuid.UUID{you, defender})
}

// theRiverWarlockDiscarded compares the discards. An on-disk key.
var theRiverWarlockDiscarded = effects.RunThen("prompt-run/the-river-warlock-discarded", func(ctx *effects.Context, r game.RunDone) error {
	if len(r.Carry) < 2 {
		return nil
	}
	you, defender := r.Carry[0], r.Carry[1]
	mine, theirs := -1, -1
	for _, l := range r.Landed {
		if len(l.Cards) == 0 {
			continue
		}
		c, ok := ctx.Game.LookupCardForEffect(l.Cards[0])
		if !ok {
			continue
		}
		mv, _ := ctx.Game.ManaValueForEffect(c)
		switch l.Seat {
		case you:
			mine = mv
		case defender:
			theirs = mv
		}
	}
	if mine < 0 || theirs < 0 || mine < theirs {
		return nil
	}
	return effects.ChooseFromRevealedHand{
		Player: defender,
		Filter: effects.Nonland(),
		Label:  "nonland card",
		Look:   true,
		Exile:  true,
		Linked: true,
		Then:   theRiverWarlockReturn,
	}.Apply(ctx)
})

// theRiverWarlockReturn returns the exiled card when the Warlock leaves.
// An on-disk key.
var theRiverWarlockReturn = effects.ExiledUntilSourceLeavesToHand("revealed-pick/the-river-warlock-return",
	"The River Warlock — the exiled card returns to its owner's hand")
