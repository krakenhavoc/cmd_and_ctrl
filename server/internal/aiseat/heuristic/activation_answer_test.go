package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// activation_answer_test.go is #6770's Config.ActivationsKeepAnswer
// (activation_answer.go).

func activationsSpendAnswer() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.ActivationsKeepAnswer = false })
}

// answerRow is an enchantment of the bot's with one activated row.
func answerRow(name, label, cost string, tap bool) protocol.CardView {
	c := enchantment(cardID(5), 0, name, "{B}")
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Label: label, ManaCost: cost, TapCost: tap}}
	return c
}

// answerTable is judged-187c1d3e-1088-s1 cut down: a five-mana
// counterspell in hand, `lands` Mountains, src with one activation on
// offer, a dead Titan of the bot's, an opposing 5/5, and opponents with
// cards in hand. active is whose turn it is.
func answerTable(t *testing.T, src protocol.CardView, lands, active int, step, label string, targets ...map[string]string) aiseat.Input {
	t.Helper()
	counter := counterspell(cardID(20))
	counter.ManaCost = "{3}{R}{R}"
	bf := append([]protocol.CardView{src, creature(cardID(6), 2, "Giant", 5, 5)}, manaLands(lands, 0, 100)...)
	v := newView([]protocol.PlayerView{
		newSeat(0, withHand(counter), withLife(40), withGraveyard(creature(cardID(30), 0, "Dead Titan", 6, 6))),
		newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)),
	}, withBattlefield(bf...), withTurn(8, active, step))
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), activateMove(t, 0, cardID(5), label, nil, targets...))
}

const reclaim = "Phyrexian Reclamation: return Dead Titan"

func reclamationTable(t *testing.T, lands, active int, step string) aiseat.Input {
	t.Helper()
	src := answerRow("Phyrexian Reclamation", "{1}{R}, Pay 2 life: Return target creature card from your graveyard to your hand.", "{1}{R}", false)
	src.ActivatedAbilities[0].LifeCost = 2
	in := answerTable(t, src, lands, active, step, reclaim, cardTarget(cardID(30)))
	in.Moves[1].Cost = &legal.MoveCost{Life: 2}
	return in
}

// The bot returned a creature card in an opponent's main phase, and the
// counterspell was dead until it untapped. The end step before its turn
// returns the same card.
func TestReclamationWaitsForTheCounterspell(t *testing.T) {
	in := reclamationTable(t, 6, 1, "precombat_main")
	if got := chose(t, in, decide(t, activationsSpendAnswer(), in)); got != reclaim {
		t.Fatalf("with ActivationsKeepAnswer off chose %q; the test no longer shows the difference", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" {
		t.Errorf("chose %q (%q), want the counterspell's mana kept", got, d.Reason)
	}
}

// In the last opponent's end step the mana empties before anything else
// wants it, so the activation is made.
func TestReclamationIsPaidInTheEndStepBeforeMyTurn(t *testing.T) {
	in := reclamationTable(t, 6, 2, "end")
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != reclaim {
		t.Errorf("chose %q, want the activation the bot waited with", got)
	}
}

// Seven lands pay for both, and four never paid for the counterspell.
func TestActivationIsNotChargedForAnAnswerItLeavesAlone(t *testing.T) {
	for _, lands := range []int{7, 4} {
		in := reclamationTable(t, lands, 1, "precombat_main")
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != reclaim {
			t.Errorf("%d lands: chose %q, want the activation", lands, got)
		}
	}
}

// An opponent's stack item takes the card out of the graveyard, so the
// end step could not return it.
func TestReclamationDoesNotWaitForACardUnderThreat(t *testing.T) {
	in := reclamationTable(t, 6, 1, "precombat_main")
	in.View.StackItems = []protocol.StackItemView{{
		ID: "exile", Kind: "activated", Controller: seatID(1).String(), Label: "Exile target card from a graveyard",
		Targets: []protocol.TargetRefView{{Kind: "card", ID: cardID(30)}},
	}}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != reclaim {
		t.Errorf("chose %q, want the card saved now", got)
	}
}

// A strong activation with no equal later still beats a speculative hold.
func TestStrongActivationBeatsTheCounterspell(t *testing.T) {
	src := answerRow("Visara's Seal", "{1}{R}, {T}: Destroy target creature.", "{1}{R}", true)
	src.ActivatedAbilities[0].Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	in := answerTable(t, src, 6, 1, "precombat_main", "Seal: destroy Giant", cardTarget(cardID(6)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Seal: destroy Giant" {
		t.Errorf("chose %q, want the kill", got)
	}
}

// An activation worth less than the hold waits even when the end step
// would not make it: here the shield is worth the game against a board
// that kills the bot.
func TestActivationWorthLessThanAShieldWaits(t *testing.T) {
	const kill = "Seal: destroy Bear"
	src := answerRow("Visara's Seal", "{1}{R}, {T}: Destroy target creature.", "{1}{R}", true)
	src.ActivatedAbilities[0].Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	in := answerTable(t, src, 3, 1, "precombat_main", kill, cardTarget(cardID(7)))
	v := in.View
	v.Seats[0].Life = 6
	v.Seats[0].Hand.Cards = []protocol.CardView{shield(cardID(20))}
	v.Battlefield.Cards = append(v.Battlefield.Cards, creature(cardID(7), 2, "Bear", 2, 2), creature(cardID(8), 2, "Giant", 6, 6))
	in = input(0, v, passMove(0), activateMove(t, 0, cardID(5), kill, nil, cardTarget(cardID(7))),
		castMove(t, 0, cardID(20), "Cast Teferi's Protection"))
	if got := chose(t, in, decide(t, activationsSpendAnswer(), in)); got != kill {
		t.Fatalf("with ActivationsKeepAnswer off chose %q; the test no longer shows the difference", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("chose %q, want the shield's mana kept", got)
	}
}

// In the bot's own main phase a surveil that taps it out waits for the
// end step before its next turn, and is made there.
func TestSurveilWaitsInMyMainPhase(t *testing.T) {
	const surveil = "Dig Site: surveil 1"
	src := answerRow("Dig Site", "{5}: Surveil 1.", "{5}", false)
	table := func(lands, active int, step string) aiseat.Input {
		return answerTable(t, src, lands, active, step, surveil)
	}
	// LaterActivationsKeepAnswer (later_answer.go) keeps this mana too, so
	// it is off on both sides here.
	alone := func(on bool) *heuristic.Policy {
		return withConfig(func(c *heuristic.Config) {
			c.ActivationsKeepAnswer, c.LaterActivationsKeepAnswer = on, false
		})
	}
	in := table(5, 0, "postcombat_main")
	if got := chose(t, in, decide(t, alone(false), in)); got != surveil {
		t.Fatalf("with ActivationsKeepAnswer off chose %q; the test no longer shows the difference", got)
	}
	if got := chose(t, in, decide(t, alone(true), in)); got != "Pass priority" {
		t.Errorf("chose %q, want the counterspell's mana kept", got)
	}
	in = table(5, 2, "end")
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != surveil {
		t.Errorf("end step before my turn: chose %q, want the surveil", got)
	}
}

func TestActivationsKeepAnswerIsOffInBaselineConfig(t *testing.T) {
	if heuristic.BaselineConfig().ActivationsKeepAnswer || !heuristic.DefaultConfig().ActivationsKeepAnswer {
		t.Error("ActivationsKeepAnswer: want on in DefaultConfig and off in BaselineConfig")
	}
}
