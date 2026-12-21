package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// resolution_life_test.go is #7056 and #7057: the life a spell's own
// resolution takes from the bot is charged to its cast. Each test fails
// with Config.PriceResolutionLife off.

func freeResolutionLife() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceResolutionLife = false
	return heuristic.NewWithConfig(cfg)
}

// reanimateBoard is seat 0's main phase on `life`, Reanimate in hand
// and Goldspan Dragon (mana value 5) in seat 1's graveyard.
func reanimateBoard(life int) protocol.GameView {
	rean := spell(cardID(30), 0, "Reanimate", "{B}")
	rean.TypeLine = "Sorcery"
	rean.Purpose = targetEntries(protocol.TargetPurposeView{Slot: 0, Reanimates: true})
	rean.Purpose.LosesLifeTargetManaValue = true
	dragon := graveyardCardView(cardID(50), 1, "Goldspan Dragon", "Creature — Dragon", "{3}{R}{R}")
	dragon.Power, dragon.Toughness = 4, 4
	return newView([]protocol.PlayerView{
		newSeat(0, withLife(life), withHand(rean)),
		newSeat(1, withGraveyard(dragon)),
	}, withTurn(16, 0, "precombat_main"), withBattlefield(manaLands(3, 0, 100)...))
}

// 56002 B, turn 16: Reanimate on Goldspan Dragon at 9 left the bot on 4,
// dead two turns later. The 5 life is charged, and at 5 the cast is
// refused.
func TestReanimateIsChargedItsTargetsManaValue(t *testing.T) {
	const label = "Cast Reanimate targeting Goldspan Dragon"
	on, off := heuristic.New(), freeResolutionLife()
	at := func(pol *heuristic.Policy, life int) float64 {
		in := input(0, reanimateBoard(life), passMove(0), castMove(t, 0, cardID(30), label, cardTarget(cardID(50))))
		return rankValue(t, pol, in, label)
	}
	if lo, hi := at(on, 9), at(on, 30); lo >= hi {
		t.Errorf("Reanimate at 9 life scores %.2f, at 30 %.2f; want lower at 9", lo, hi)
	}
	in := input(0, reanimateBoard(5), passMove(0), castMove(t, 0, cardID(30), label, cardTarget(cardID(50))))
	if got := chose(t, in, decide(t, on, in)); got == label {
		t.Errorf("at 5 life chose %q; the 5 life it loses kills the bot", got)
	}
	if got := chose(t, in, decide(t, off, in)); got != label {
		t.Errorf("with PriceResolutionLife off chose %q, want the old free cast", got)
	}
}

// 55505 A, turn 40: Ashes to Ashes at 11 left the bot on 6, swung out
// the next turn. Its 5 damage is declared and charged; at 5 it is
// refused.
func TestAshesToAshesIsChargedItsDamage(t *testing.T) {
	ashes := spell(cardID(30), 0, "Ashes to Ashes", "{1}{B}{B}")
	ashes.TypeLine = "Sorcery"
	ashes.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}, DamagesController: 5}
	board := func(life int) protocol.GameView {
		return newView([]protocol.PlayerView{
			newSeat(0, withLife(life), withHand(ashes)),
			newSeat(1),
		}, withTurn(40, 0, "precombat_main"), withBattlefield(append(manaLands(3, 0, 100),
			creature(cardID(40), 1, "Atraxa", 4, 4, keywords("flying")),
			creature(cardID(41), 1, "Bear", 2, 2))...))
	}
	const label = "Cast Ashes to Ashes"
	move := castMove(t, 0, cardID(30), label, cardTarget(cardID(40)), cardTarget(cardID(41)))
	on, off := heuristic.New(), freeResolutionLife()
	in := input(0, board(5), passMove(0), move)
	if got := chose(t, in, decide(t, on, in)); got == label {
		t.Errorf("at 5 life chose %q; its 5 damage kills the bot", got)
	}
	if got := chose(t, in, decide(t, off, in)); got != label {
		t.Errorf("with PriceResolutionLife off chose %q, want the old free cast", got)
	}
	lo := rankValue(t, on, input(0, board(11), passMove(0), move), label)
	hi := rankValue(t, on, input(0, board(40), passMove(0), move), label)
	if lo >= hi {
		t.Errorf("Ashes to Ashes at 11 life scores %.2f, at 40 %.2f; want lower at 11", lo, hi)
	}
}

// 56709 A, turn 20, baseline1's end step: Rapid Hybridization on
// Goldspan Dragon under baseline1's Purphoros dealt the bot on 4 the 2
// that the next creature finished. The Frog Lizard's entering is
// charged, and the cast is passed.
func TestRemovalGiftingATokenIsChargedTheReceiversEnterDamage(t *testing.T) {
	hybrid := removalReturning(cardID(30), "Rapid Hybridization", "{U}", threeThree())
	purphoros := enterPinger(creature(cardID(60), 1, "Purphoros, God of the Forge", 6, 5, keywords("indestructible")), 2)
	dragon := creature(cardID(40), 1, "Goldspan Dragon", 4, 4, keywords("flying", "haste"))
	board := func(life int) protocol.GameView {
		return newView([]protocol.PlayerView{
			newSeat(0, withLife(life), withHand(hybrid)),
			newSeat(1),
		}, withTurn(20, 1, "end"), withBattlefield(append(manaLands(2, 0, 100), purphoros, dragon)...))
	}
	const label = "Cast Rapid Hybridization targeting Goldspan Dragon"
	move := castMove(t, 0, cardID(30), label, cardTarget(cardID(40)))
	on, off := heuristic.New(), freeResolutionLife()
	in := input(0, board(4), passMove(0), move)
	if got := chose(t, in, decide(t, off, in)); got != label {
		t.Fatalf("with PriceResolutionLife off chose %q, want the old cast (the position must reproduce)", got)
	}
	if got := chose(t, in, decide(t, on, in)); got == label {
		t.Errorf("at 4 life under Purphoros chose %q; want to pass", got)
	}
	in = input(0, board(2), passMove(0), move)
	if got := chose(t, in, decide(t, on, in)); got == label {
		t.Errorf("at 2 life chose %q; Purphoros's 2 kills the bot", got)
	}
	// Without the payoff the cast is the same as before.
	noPing := newView([]protocol.PlayerView{newSeat(0, withLife(4), withHand(hybrid)), newSeat(1)},
		withTurn(20, 1, "end"), withBattlefield(append(manaLands(2, 0, 100), dragon)...))
	in = input(0, noPing, passMove(0), move)
	if a, b := rankValue(t, on, in, label), rankValue(t, off, in, label); !nearly(a, b) {
		t.Errorf("with no payoff the cast scores %.3f, want the old %.3f", a, b)
	}
}
