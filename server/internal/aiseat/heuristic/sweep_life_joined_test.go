package heuristic_test

import (
	"fmt"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sweep_life_joined_test.go is #9044's Config.JoinSweepLifeLoss: the life a
// sweep costs and the life its deaths take are one loss.

const joinBig = 40 // the 5/9 only X=9 reaches

// joinCase is judged111's seed 11110203, round 8, cut down: the bot with
// Toxic Deluge, seat 1 with Ms. Bumbleflower (5/9), seat 2 with Cruel
// Celebrant and its Vampires, nothing else above toughness 4. From X=4 up the
// deaths drain 6.
type joinCase struct {
	life int
	// hand is what it holds beside the Deluge, each card offered at the 5/9.
	hand []protocol.CardView
	xs   []int
}

// joinWindow is that board with no removal in hand.
func joinWindow(life int, xs ...int) joinCase {
	return joinCase{life: life, xs: xs}
}

func putrefy() protocol.CardView {
	c := spell(cardID(2), 0, "Putrefy", "{1}{B}{G}")
	c.TypeLine = "Instant"
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	return c
}

func (c joinCase) input(t *testing.T) aiseat.Input {
	t.Helper()
	big := creature(cardID(joinBig), 1, "Ms. Bumbleflower", 5, 9, withCost("{1}{G}{W}{U}"))
	celebrant := creature(cardID(50), 2, "Cruel Celebrant", 1, 2, withCost("{W}{B}"))
	celebrant.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Each opponent loses 1 life, you gain 1 life",
		Purpose: &protocol.PurposeView{DeathPayoff: true, LoseLifeEachOpponent: 1, LifeGain: 1}}}
	bf := append(manaLandsAnyColour(6), big, celebrant,
		creature(cardID(51), 2, "Temple Altisaur", 3, 4, withCost("{4}{W}")),
		creature(cardID(52), 2, "Skeleton Crew", 3, 3, withCost("{3}{B}")),
		creature(cardID(53), 2, "Oathsworn Vampire", 2, 2, withCost("{1}{B}")),
		creature(cardID(54), 2, "Charismatic Conqueror", 2, 2, withCost("{1}{W}")),
		creature(cardID(55), 2, "Clavileño, First of the Blessed", 2, 2, withCost("{1}{W}{B}")))
	v := newView([]protocol.PlayerView{newSeat(0, withLife(c.life), withHand(append([]protocol.CardView{toxicDeluge(cardID(1))}, c.hand...)...)),
		newSeat(1), newSeat(2), newSeat(3)},
		withTurn(8, 0, "precombat_main"), withBattlefield(bf...))
	moves := []legal.Move{passMove(0)}
	for _, x := range c.xs {
		m := delugeCast(t, cardID(1), x)
		m.Label = fmt.Sprintf("Deluge X=%d", x)
		m.Cost = &legal.MoveCost{Mana: "{2}{B}"}
		moves = append(moves, m)
	}
	for _, h := range c.hand {
		m := castMove(t, 0, h.InstanceID, h.Name+" at Ms. Bumbleflower", map[string]string{"kind": "card", "id": cardID(joinBig)})
		m.Cost = &legal.MoveCost{Mana: h.ManaCost}
		moves = append(moves, m)
	}
	return input(0, v, moves...)
}

func lifeApart(c *heuristic.Config) { c.JoinSweepLifeLoss = false }

func joinedPick(t *testing.T, in aiseat.Input, change func(*heuristic.Config)) string {
	t.Helper()
	cfg := heuristic.DefaultConfig()
	if change != nil {
		change(&cfg)
	}
	return moveLabel(in, decide(t, heuristic.NewWithConfig(cfg), in))
}

func TestJoinSweepLifeLossSwitch(t *testing.T) {
	if !heuristic.DefaultConfig().JoinSweepLifeLoss || heuristic.BaselineConfig().JoinSweepLifeLoss {
		t.Error("want JoinSweepLifeLoss on in DefaultConfig and off in BaselineConfig")
	}
}

// The issue's own window: on 18 life with Putrefy in hand and the mana for
// both, X=9 would leave the bot on 3 after the drains.
func TestTheRecordedDelugeIsNotCastForNine(t *testing.T) {
	c := joinWindow(18, 17, 2, 3, 4, 9)
	c.hand = []protocol.CardView{putrefy()}
	in := c.input(t)
	if got := joinedPick(t, in, nil); got != "Putrefy at Ms. Bumbleflower" && got != "Deluge X=4" {
		t.Errorf("the bot chose %q, want Putrefy at the 5/9 or the Deluge for 4", got)
	}
	if got := joinedPick(t, in, lifeApart); got != "Deluge X=9" {
		t.Errorf("with the switch off the bot chose %q, want X=9: the test shows no difference", got)
	}
}

// At 15 life X=9 leaves 6 and the drains leave 9; together they kill.
func TestAnXAndDrainsThatKillTogetherAreRefused(t *testing.T) {
	in := joinWindow(15, 9).input(t)
	if got := joinedPick(t, in, nil); got != "Pass priority" {
		t.Errorf("at 15 life the bot chose %q, want a pass", got)
	}
	if got := joinedPick(t, in, lifeApart); got != "Deluge X=9" {
		t.Errorf("with the switch off the bot chose %q, want X=9: the test shows no difference", got)
	}
	// One life more leaves it on 1, LifeFloor: priced, not refused.
	if v := castPrice(t, joinWindow(16, 9).input(t), "Deluge X=9", nil); v < -100 {
		t.Errorf("at 16 life X=9 is priced %.2f, want no refusal", v)
	}
}

// Without the removal, 18 life is not enough for X=9 beside the drains.
func TestTheDrainsMakeTheLargerXTooDear(t *testing.T) {
	in := joinWindow(18, 17, 2, 3, 4, 9).input(t)
	if got := joinedPick(t, in, nil); got != "Deluge X=4" {
		t.Errorf("the bot chose %q, want X=4", got)
	}
	if got := joinedPick(t, in, lifeApart); got != "Deluge X=9" {
		t.Errorf("with the switch off the bot chose %q, want X=9: the test shows no difference", got)
	}
}

// The two parts together are charged once: going from 18 life to 3, and no
// more.
func TestTheJoinedLossIsChargedOnce(t *testing.T) {
	in := joinWindow(18, 9).input(t)
	w := heuristic.DefaultWeights()
	want := w.LifeCostValue(18, 15) - w.LifeCostValue(18, 9) - w.LifeCostValue(18, 6)
	if got := castPrice(t, in, "Deluge X=9", lifeApart) - castPrice(t, in, "Deluge X=9", nil); got < want-1e-6 || got > want+1e-6 {
		t.Errorf("the switch charges %.4f more, want %.4f", got, want)
	}
}

func noDrains(in aiseat.Input) aiseat.Input {
	for i := range in.View.Battlefield.Cards {
		in.View.Battlefield.Cards[i].AbilityRows = nil
	}
	return in
}

// wrathCase swaps the Deluge for a wrath that pays no X, with life in its
// declared cost.
func wrathCase(t *testing.T, life, cost int) aiseat.Input {
	t.Helper()
	in := joinWindow(life).input(t)
	wrath := sorcery(cardID(1), 0, "Wrath", "{2}{B}{B}", &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "destroy"}})
	in.View.Seats[0].Hand.Cards[0] = wrath
	m := stampedCast(t, cardID(1), "Wrath", "{2}{B}{B}")
	m.Cost.Life = cost
	in.Moves = []legal.Move{passMove(0), m}
	return in
}

func TestOnePartAloneKeepsItsPrice(t *testing.T) {
	for name, c := range map[string]struct {
		in    aiseat.Input
		label string
	}{
		"an X with no drains":      {noDrains(joinWindow(12, 9).input(t)), "Deluge X=9"},
		"drains with no life paid": {wrathCase(t, 12, 0), "Wrath"},
		"life paid with no drains": {noDrains(wrathCase(t, 12, 5)), "Wrath"},
	} {
		if on, off := castPrice(t, c.in, c.label, nil), castPrice(t, c.in, c.label, lifeApart); on != off {
			t.Errorf("%s: priced %.4f with the switch on, %.4f off; want no change", name, on, off)
		}
	}
}

// Life in the declared cost is joined too: 6 and the 6 drains at 12 life kill.
func TestAFixedLifeCostIsJoinedToTheDrains(t *testing.T) {
	in := wrathCase(t, 12, 6)
	if on, off := castPrice(t, in, "Wrath", nil), castPrice(t, in, "Wrath", lifeApart); on > -100 || off < -100 {
		t.Errorf("priced %.2f with the switch on, %.2f off; want it refused only with the switch on", on, off)
	}
}

// And the bot's own Life Insurance: X=6 and six deaths at 13 life leave 1,
// which was charged in parts.
func TestTheBotsOwnDeathLossIsJoinedToTheX(t *testing.T) {
	in := insuranceBoard(t, 13, true)
	on, off := castPrice(t, in, insuranceDeluge, nil), castPrice(t, in, insuranceDeluge, lifeApart)
	if on >= off || on < -100 {
		t.Errorf("priced %.2f with the switch on, %.2f off; want more charged, and no refusal", on, off)
	}
}

// An activated sweep that costs life is read the same way: Kokusho's doubled
// drain of 10 and 2 life paid are the bot's last 12.
func TestAnActivatedSweepsLifeIsJoinedToTheDrains(t *testing.T) {
	board := func(cost int) aiseat.Input {
		in := teysaBoard(t, 12)
		for i := range in.Moves {
			if in.Moves[i].Label == elspethMinus {
				in.Moves[i].Cost.Life = cost
			}
		}
		return in
	}
	if on, off := castPrice(t, board(2), elspethMinus, nil), castPrice(t, board(2), elspethMinus, lifeApart); on > -100 || off < -100 {
		t.Errorf("priced %.2f with the switch on, %.2f off; want it refused only with the switch on", on, off)
	}
	if on, off := castPrice(t, board(0), elspethMinus, nil), castPrice(t, board(0), elspethMinus, lifeApart); on != off {
		t.Errorf("with no life paid: priced %.4f with the switch on, %.4f off; want no change", on, off)
	}
}
