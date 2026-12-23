package game

import (
	"testing"

	"github.com/google/uuid"
)

// auto_answer_cant_pay_energy_test.go — #7486: a fixed energy payment
// (ADR 0129 §3) its chooser has too few counters for is declined for
// them through #6804's machinery, and one they can fund is still asked.

func queueCantPayEnergy(t *testing.T, g *Game, payer uuid.UUID, n int, paid, declined *int) *PendingChoice {
	t.Helper()
	id := queueEnergyPayment(t, g, EnergyPayment{
		Chooser: payer, Source: uuid.New(), N: n, Question: "Aurora Shifter — pay " + EnergyPaymentWords(n) + "?",
		Then: testPayUnlessHook, Carry: payUnlessHookCarry(
			func(*Game) error { *paid++; return nil },
			func(*Game) error { *declined++; return nil }),
	})
	return choiceByID(g, id)
}

// The done-when: a seat short of energy is answered without a click, the
// decline branch runs, and the log names the cost with no key.
func TestAnUnpayableEnergyPaymentIsDeclinedAndLogged(t *testing.T) {
	for _, have := range []int{0, 1} {
		g := newActiveGame(t)
		payer := g.Seats[0]
		setEnergyForTest(t, g, payer, have)
		var paid, declined int
		c := queueCantPayEnergy(t, g, payer.ID, 2, &paid, &declined)
		id, chooser, ok := g.NextAutoAnswer()
		if !ok || id != c.ID || chooser != payer.ID {
			t.Fatalf("%d {E}: NextAutoAnswer = %v %v %v, want the payment its payer can't fund", have, id, chooser, ok)
		}
		seq, err := g.AutoAnswer(id)
		if err != nil {
			t.Fatal(err)
		}
		if choiceByID(g, c.ID) != nil {
			t.Fatalf("%d {E}: the prompt is still open", have)
		}
		if paid != 0 || declined != 1 {
			t.Errorf("%d {E}: paid %d declined %d, want the decline branch once", have, paid, declined)
		}
		if PlayerEnergy(payer) != have {
			t.Errorf("%d {E}: energy = %d, want it untouched", have, PlayerEnergy(payer))
		}
		var ev *Event
		for i := range g.Events {
			if g.Events[i].Seq == seq {
				ev = &g.Events[i]
			}
		}
		if ev == nil || ev.Kind != EventAutoAnswer || ev.Actor != payer.ID || ev.Call != AutoAnswerCallCantPay ||
			ev.Label != "{E}{E}" || ev.AnswerKey != "" {
			t.Errorf("%d {E}: event = %+v, want the payer's cant_pay for {E}{E} with no key", have, ev)
		}
	}
}

// Still asked: a seat with the energy, a bot, a controlled seat, a seat
// owing another answer first, and a prompt undone once.
func TestAnEnergyPaymentThatMightBePaidIsAsked(t *testing.T) {
	for _, tc := range []struct {
		name  string
		have  int
		setup func(g *Game, p *Player, c *PendingChoice)
	}{
		{"exactly enough", 2, func(*Game, *Player, *PendingChoice) {}},
		{"more than enough", 5, func(*Game, *Player, *PendingChoice) {}},
		{"a bot", 0, func(_ *Game, p *Player, _ *PendingChoice) { p.IsBot = true }},
		{"another answer owed", 0, func(g *Game, p *Player, _ *PendingChoice) {
			g.PendingChoices = append(g.PendingChoices, &PendingChoice{ID: uuid.New(), Kind: PendingChoiceMana, Chooser: p.ID})
		}},
		{"undone once", 0, func(g *Game, _ *Player, c *PendingChoice) { g.MarkAskedByHand(c.ID, AskedByHandUndone) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := newActiveGame(t)
			p := g.Seats[0]
			setEnergyForTest(t, g, p, tc.have)
			var paid, declined int
			c := queueCantPayEnergy(t, g, p.ID, 2, &paid, &declined)
			tc.setup(g, p, c)
			if id, _, ok := g.NextAutoAnswer(); ok && id == c.ID {
				t.Fatal("declined a payment the player might make")
			}
			if paid != 0 || declined != 0 {
				t.Errorf("paid %d declined %d, want nothing run", paid, declined)
			}
		})
	}
}

// A controlled seat's prompt is the controller's to answer (ADR 0167 §4).
func TestAnUnpayableEnergyPaymentOfAControlledSeatIsAsked(t *testing.T) {
	g := newActiveGame(t)
	p := g.Seats[0]
	setEnergyForTest(t, g, p, 0)
	var paid, declined int
	c := queueCantPayEnergy(t, g, p.ID, 1, &paid, &declined)
	g.WithWriteLock(func() {
		if !g.cantPayPromptLocked(c) {
			t.Fatal("precondition: the uncontrolled seat is declined")
		}
		g.PlayerControls = append(g.PlayerControls, PlayerControl{
			Controller: g.Seats[1].ID, Controlled: p.ID, Until: ControlUntilTurn, Stage: ControlTurn, TurnSeq: g.Turn.Seq,
		})
		if g.cantPayPromptLocked(c) {
			t.Error("a controlled seat's payment was declined for it")
		}
	})
}
