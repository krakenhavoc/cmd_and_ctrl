package ws

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trig135: Rotting Regisaur's "discard a card" and Phyrexian Arena's draw
// at the same upkeep. With no cards in hand the pre-sort puts the discard
// first, so it discards nothing and the card drawn is kept; with a card in
// hand the draw goes first and the discard chooses from both.
func TestPresortPlaysRottingRegisaurByTheHand(t *testing.T) {
	const (
		regisaurOracle = "acdbaa99-18c9-4aa1-8797-69837ca7d8f5"
		arenaOracle    = "ee579a32-a048-4335-b966-231ba731cdea"
	)
	upkeepHolding := func(held int) func(*testing.T, *game.Game) *game.Player {
		return func(t *testing.T, g *game.Game) *game.Player {
			me := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
			presortPermanent(t, g, me, "Rotting Regisaur", "Creature — Zombie Dinosaur", regisaurOracle, 7, 6)
			presortPermanent(t, g, me, "Phyrexian Arena", "Enchantment", arenaOracle, 0, 0)
			g.WithWriteLock(func() { me.Hand.Cards = me.Hand.Cards[:held] })
			effectstest.ToNextUpkeep(t, g)
			return me
		}
	}
	playPresortCases(t, []presortCase{
		{"an empty hand", upkeepHolding(0), "Rotting Regisaur", func(t *testing.T, g *game.Game, me *game.Player) {
			if n := me.Hand.Size(); n != 1 || len(g.PendingChoices) != 0 {
				t.Errorf("%d cards in hand with %d prompts, want Arena's card kept and no discard to make", n, len(g.PendingChoices))
			}
		}},
		{"a card in hand", upkeepHolding(1), "Phyrexian Arena", func(t *testing.T, g *game.Game, me *game.Player) {
			// The Regisaur's discard chooses from the card held and Arena's.
			if n := me.Hand.Size(); n != 2 || len(g.PendingChoices) == 0 {
				t.Errorf("%d cards in hand with %d prompts, want 2 and the Regisaur's discard", n, len(g.PendingChoices))
			}
		}},
	})
}

// #9895: Necrogen Mists' "at the beginning of each player's upkeep, that
// player discards a card" on its controller's own upkeep, beside Phyrexian
// Arena's draw: the draw first with a card in hand, the discard first
// with none.
func TestPresortPlaysNecrogenMistsOnYourOwnUpkeep(t *testing.T) {
	const (
		mistsOracle = "db25d48e-e5eb-4364-9d7a-f9757ee4ccbe"
		arenaOracle = "ee579a32-a048-4335-b966-231ba731cdea"
	)
	upkeepHolding := func(held int) func(*testing.T, *game.Game) *game.Player {
		return func(t *testing.T, g *game.Game) *game.Player {
			me := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
			presortPermanent(t, g, me, "Necrogen Mists", "Enchantment", mistsOracle, 0, 0)
			presortPermanent(t, g, me, "Phyrexian Arena", "Enchantment", arenaOracle, 0, 0)
			g.WithWriteLock(func() { me.Hand.Cards = me.Hand.Cards[:held] })
			effectstest.ToNextUpkeep(t, g)
			return me
		}
	}
	playPresortCases(t, []presortCase{
		{"an empty hand", upkeepHolding(0), "Necrogen Mists", func(t *testing.T, g *game.Game, me *game.Player) {
			if n := me.Hand.Size(); n != 1 || len(g.PendingChoices) != 0 {
				t.Errorf("%d cards in hand with %d prompts, want Arena's card kept and no discard to make", n, len(g.PendingChoices))
			}
		}},
		{"a card in hand", upkeepHolding(1), "Phyrexian Arena", func(t *testing.T, g *game.Game, me *game.Player) {
			if n := me.Hand.Size(); n != 2 || len(g.PendingChoices) == 0 {
				t.Errorf("%d cards in hand with %d prompts, want 2 and the Mists' discard", n, len(g.PendingChoices))
			}
		}},
	})
}
