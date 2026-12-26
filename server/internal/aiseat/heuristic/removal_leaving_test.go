package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// removal_leaving_test.go — #8591: a removal pick at an opposing creature
// that a delayed trigger takes away this turn.

func withoutRemovalSeesLeaving() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.RemovalSeesLeaving = false })
}

// goneAt is a delayed trigger of seat 1's that takes card id away at step
// `at`: myriad's end-of-combat exile, encore's end-step sacrifice.
func goneAt(id, at, how string) viewOpt {
	return withDelayed(protocol.DelayedTriggerView{
		ID: "d8591", Controller: seatID(1).String(), At: at, Cards: []string{id},
		Removes: &protocol.DelayedRemovalView{How: how, Cards: []string{id}},
	})
}

// myriadBoard is seed 11800103, round 7, cut down: seat 1's Chittering
// Dispatcher attacks seat 2, and its myriad copy (cardID(2)) attacks the
// bot, seat 0, on `life`. The bot holds a plain destroy spell.
func myriadBoard(life int, step string, opts ...viewOpt) protocol.GameView {
	kill := spell(cardID(30), 0, "Doom Blade", "{1}{B}")
	kill.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	orig := creature(cardID(1), 1, "Chittering Dispatcher", 2, 3, tapped())
	copyTok := asToken(creature(cardID(2), 1, "Chittering Dispatcher", 2, 3, tapped()))
	if step != "precombat_main" {
		orig.AttackingTarget = seatID(2).String()
		copyTok.AttackingTarget = seatID(0).String()
	}
	all := append([]viewOpt{
		withTurn(7, 1, step),
		withBattlefield(append(manaLands(2, 0, 100), orig, copyTok)...),
	}, opts...)
	return newView([]protocol.PlayerView{
		newSeat(0, withLife(life), withHand(kill)),
		newSeat(1),
		newSeat(2),
	}, all...)
}

const killCopy = "Cast Doom Blade targeting Chittering Dispatcher"

func killCopyValue(t *testing.T, p *heuristic.Policy, v protocol.GameView) float64 {
	t.Helper()
	return rankValue(t, p, input(0, v, passMove(0), castMove(t, 0, cardID(30), killCopy, cardTarget(cardID(2)))), killCopy)
}

// The myriad copy is exiled at end of combat whatever the bot does: the
// spell buys only the 2 damage the copy would deal. At 30 life that is not
// worth a card, and the pick is priced below the same creature staying.
func TestRemovalAtAMyriadCopyBuysOnlyItsDamage(t *testing.T) {
	gone := myriadBoard(30, "declare_attackers", goneAt(cardID(2), "end_combat", "exile"))
	stays := myriadBoard(30, "declare_attackers")
	on, off := heuristic.New(), withoutRemovalSeesLeaving()
	if lo, hi := killCopyValue(t, on, gone), killCopyValue(t, on, stays); lo >= hi {
		t.Errorf("the leaving copy scores %.2f, the staying creature %.2f; want lower for the copy", lo, hi)
	}
	in := input(0, gone, passMove(0), castMove(t, 0, cardID(30), killCopy, cardTarget(cardID(2))))
	if got := chose(t, in, decide(t, on, in)); got == killCopy {
		t.Errorf("at 30 life chose %q; the copy is exiled at end of combat anyway", got)
	}
	if a, b := killCopyValue(t, off, gone), killCopyValue(t, off, stays); a != b {
		t.Errorf("with RemovalSeesLeaving off the leaving copy scores %.2f, the staying one %.2f; want the old price for both", a, b)
	}
	// The damage it would deal is still worth more the lower the bot's life.
	if lo, hi := killCopyValue(t, on, myriadBoard(30, "declare_attackers", goneAt(cardID(2), "end_combat", "exile"))),
		killCopyValue(t, on, myriadBoard(5, "declare_attackers", goneAt(cardID(2), "end_combat", "exile"))); lo >= hi {
		t.Errorf("the leaving copy scores %.2f at 30 life and %.2f at 5; want more at 5", lo, hi)
	}
}

// A token leaving at the end step that attacks another seat does nothing
// to the bot before it goes (seed 11800102, round 13: Putrefy at an encore
// token, here aimed at seat 2).
func TestRemovalAtALeavingTokenAttackingAnotherSeatIsWorthNothing(t *testing.T) {
	v := myriadBoard(20, "declare_attackers", goneAt(cardID(1), "end", "sacrifice"))
	const label = "Cast Doom Blade targeting the encore token"
	in := input(0, v, passMove(0), castMove(t, 0, cardID(30), label, cardTarget(cardID(1))))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == label {
		t.Errorf("chose %q; the token attacks another seat and is sacrificed at the end step", got)
	}
	if lo, hi := rankValue(t, heuristic.New(), in, label), rankValue(t, withoutRemovalSeesLeaving(), in, label); lo >= hi {
		t.Errorf("the leaving token scores %.2f, %.2f with the switch off; want lower with it on", lo, hi)
	}
}

// Before its combat a creature that leaves at the end step may still
// attack (Sneak Attack's), so the pick keeps its price.
func TestRemovalBeforeALeavingCreaturesCombatKeepsItsPrice(t *testing.T) {
	gone := myriadBoard(30, "precombat_main", goneAt(cardID(2), "end", "sacrifice"))
	stays := myriadBoard(30, "precombat_main")
	if a, b := killCopyValue(t, heuristic.New(), gone), killCopyValue(t, heuristic.New(), stays); a != b {
		t.Errorf("before combat the leaving creature scores %.2f, the staying one %.2f; want the same", a, b)
	}
}

// #8592: seed 11800103, round 7 itself. Withering Torment's "You lose 2
// life." is declared (DamagesController), so at 7 life the spell that
// stops the copy's 2 damage costs the same 2 life and a card: it is held.
// Undeclared, as before, the cast was free and taken.
func TestWitheringTormentAtAMyriadCopyAtSevenLifeIsHeld(t *testing.T) {
	board := func(declared bool) protocol.GameView {
		v := myriadBoard(7, "declare_attackers", goneAt(cardID(2), "end_combat", "exile"))
		h := &v.Seats[0].Hand.Cards[0]
		h.Name = "Withering Torment"
		if declared {
			h.Purpose.DamagesController = 2
		}
		return v
	}
	const label = "Cast Withering Torment targeting Chittering Dispatcher"
	pick := func(v protocol.GameView) (string, float64) {
		in := input(0, v, passMove(0), castMove(t, 0, cardID(30), label, cardTarget(cardID(2))))
		return chose(t, in, decide(t, heuristic.New(), in)), rankValue(t, heuristic.New(), in, label)
	}
	got, with := pick(board(true))
	if got == label {
		t.Errorf("at 7 life chose %q; its 2 life is all the copy's attack would take", got)
	}
	if _, without := pick(board(false)); with >= without {
		t.Errorf("declared, the cast scores %.2f, undeclared %.2f; want the 2 life charged", with, without)
	}
}
