package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// rock_hold_colours_test.go is data25's 52106 B (#3615 round 11): under
// Config.RockBeforeAnyHold the bot cast Azorius Signet in place of the
// pass that held Go for the Throat, on Swamp, Mountain and Tropical
// Island. The count says the hold survives (three lands less two plus
// the Signet's net one is two), but the land left over feeds the Signet
// for {W}{U} or makes its own one mana: Go for the Throat's {B} and its
// {1} are never both there. Config.RockKeepsHoldColours pays the rock
// and then the held card through the plan's colour model.

// signetHoldTable is the window cut down: the bot's first main phase on
// turn 4, Swamp, Mountain and Island untapped, Go for the Throat held
// at an opposing 4/4 and `rock` in a hand under its maximum size whose
// dearest card costs three (so the rock is no ramp: three lands cast
// everything in hand, and rampPremium is zero).
func signetHoldTable(t *testing.T, rock protocol.CardView) (aiseat.Input, string) {
	t.Helper()
	beast := creature(cardID(1), 1, "Questing Beast", 4, 4)
	gftt := spell(cardID(20), 0, "Go for the Throat", "{1}{B}")
	gftt.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	hand := []protocol.CardView{gftt, rock}
	for i := 0; len(hand) < 5; i++ {
		hand = append(hand, creature(cardID(40+i), 0, "Centaur", 3, 3, func(c *protocol.CardView) { c.ManaCost = "{1}{G}{G}" }))
	}
	bf := []protocol.CardView{beast,
		basicOf(cardID(100), "Swamp", "{B}"), basicOf(cardID(101), "Mountain", "{R}"), basicOf(cardID(102), "Island", "{U}")}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1), newSeat(2)},
		withBattlefield(bf...), withTurn(13, 0, "precombat_main"))
	v.Turn.PriorityHolder = 0
	label := "Cast " + rock.Name
	return input(0, v, passMove(0), castMove(t, 0, rock.InstanceID, label),
		castMove(t, 0, gftt.InstanceID, "Go for the Throat the Questing Beast", cardTarget(beast.InstanceID))), label
}

func azoriusSignet() protocol.CardView {
	s := rockCard(cardID(21), "Azorius Signet", "{2}", "{W}{U}")
	s.ManaAbilities[0].ManaCost = "{1}"
	return s
}

func rockHoldCountsOnly() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.RockKeepsHoldColours = false
	return heuristic.NewWithConfig(c)
}

func TestASignetThatLeavesNoBlackForTheHeldRemovalIsNotCast(t *testing.T) {
	in, label := signetHoldTable(t, azoriusSignet())
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got == label {
		t.Errorf("the heuristic cast %q (%s): the land left feeds the Signet for {W}{U}, so Go for the Throat is unpayable", got, d.Reason)
	}
	if got := chose(t, in, decide(t, rockHoldCountsOnly(), in)); got != label {
		t.Errorf("with RockKeepsHoldColours off the heuristic chose %q (%s); the test no longer shows the difference", got, decide(t, rockHoldCountsOnly(), in).Reason)
	}
}

// Arcane Signet costs two and makes one of any colour: Swamp and the
// Signet pay Go for the Throat, so the rock still goes down first.
func TestARockThatKeepsTheHeldColourIsStillCast(t *testing.T) {
	in, label := signetHoldTable(t, rockCard(cardID(21), "Arcane Signet", "{2}", "{W|U|B|R|G}"))
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != label {
		t.Errorf("the heuristic chose %q (%s), want %q: the Swamp and the Signet pay Go for the Throat", got, d.Reason, label)
	}
}
