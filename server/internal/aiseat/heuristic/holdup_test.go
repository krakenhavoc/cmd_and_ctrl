package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// holdup_test.go is #6596's Config.PriceShieldSaves (shield_save.go) and
// Config.HoldUpMana (holdup.go).

func noHoldUp() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.HoldUpMana = false
	c.PriceShieldSaves = false
	return heuristic.NewWithConfig(c)
}

func noHoldUpOnly() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.HoldUpMana = false
	return heuristic.NewWithConfig(c)
}

// shield is a Teferi's Protection as the wire shows it: an instant with
// no target that declares survive, protect and prevent. Red mana, so the
// test lands pay for it.
func shield(id string) protocol.CardView {
	c := spell(id, 0, "Teferi's Protection", "{2}{R}")
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"survive", "protect", "prevent"}}
	return c
}

func counterspell(id string) protocol.CardView {
	c := spell(id, 0, "Counterspell", "{R}{R}")
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	c.TargetMode = "stack_spell"
	return c
}

// wrath is an opponent's Wrath of God on the stack.
func wrath(controller int, id string) (protocol.CardView, protocol.StackItemView) {
	c := spell(id, controller, "Wrath of God", "{2}{W}{W}")
	c.TypeLine = "Sorcery"
	c.Purpose = &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "destroy"}, Answers: &[]string{"remove"}}
	return c, protocol.StackItemView{ID: "item-" + id, Kind: "spell", Controller: seatID(controller).String(), SourceCardID: id}
}

func TestShieldIsCastInResponseToAWipe(t *testing.T) {
	tp := cardID(20)
	board := []protocol.CardView{
		creature(cardID(1), 0, "Dragon", 6, 6),
		creature(cardID(2), 0, "Angel", 4, 4),
	}
	w, item := wrath(1, cardID(30))
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(shield(tp))), newSeat(1), newSeat(2)},
		withBattlefield(append(board, manaLands(3, 0, 100)...)...),
		withStack(w), withStackItems(item),
		withTurn(9, 1, "precombat_main"),
	)
	v.Turn.PriorityHolder = 0
	in := input(0, v, passMove(0), castMove(t, 0, tp, "Cast Teferi's Protection"))
	if got := chose(t, in, decide(t, noHoldUp(), in)); got != "Pass priority" {
		t.Fatalf("without the shield price the heuristic chose %q: the test shows nothing", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Cast Teferi's Protection" || !strings.Contains(d.Reason, "shield") {
		t.Errorf("chose %q (%q), want Teferi's Protection in response to the wipe", got, d.Reason)
	}
}

func TestShieldIsCastAgainstALethalAttack(t *testing.T) {
	tp := cardID(20)
	giant := creature(cardID(1), 1, "Giant", 8, 8, attacking(0))
	ogre := creature(cardID(2), 1, "Ogre", 3, 3, attacking(0))
	bear := creature(cardID(3), 0, "Bear", 2, 2, blocking(ogre.InstanceID))
	for _, tc := range []struct {
		name string
		life int
		cast bool
	}{
		{"the unblocked Giant kills", 8, true},
		{"the Giant does not kill", 20, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := newView(
				[]protocol.PlayerView{newSeat(0, withHand(shield(tp)), withLife(tc.life)), newSeat(1), newSeat(2)},
				withBattlefield(append([]protocol.CardView{giant, ogre, bear}, manaLands(3, 0, 100)...)...),
				withTurn(9, 1, "declare_blockers"),
			)
			v.Turn.PriorityHolder = 0
			in := input(0, v, passMove(0), castMove(t, 0, tp, "Cast Teferi's Protection"))
			d := decide(t, heuristic.New(), in)
			got := chose(t, in, d)
			if tc.cast && got != "Cast Teferi's Protection" {
				t.Errorf("chose %q (%q), want the shield against lethal damage", got, d.Reason)
			}
			if !tc.cast && got != "Pass priority" {
				t.Errorf("chose %q (%q), want a pass: 8 damage at 20 life is not worth the shield", got, d.Reason)
			}
		})
	}
}

// Before the price, the end step before the bot's turn cast a shield with
// nothing to save, as leftover mana.
func TestShieldWithNothingToSaveIsKept(t *testing.T) {
	tp := cardID(20)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(shield(tp))), newSeat(1), newSeat(2)},
		withBattlefield(manaLands(3, 0, 100)...),
		withTurn(9, 2, "end"),
	)
	v.Turn.PriorityHolder = 0
	in := input(0, v, passMove(0), castMove(t, 0, tp, "Cast Teferi's Protection"))
	if got := chose(t, in, decide(t, noHoldUp(), in)); got != "Cast Teferi's Protection" {
		t.Fatalf("without the shield price the heuristic chose %q: the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("chose %q, want to keep the shield", got)
	}
}

// holdUpTable is the bot's own first main phase with three Mountains, a
// 3-mana creature and a hold card in hand, against three opponents with
// four cards each; opp is put on the battlefield.
func holdUpTable(t *testing.T, hold protocol.CardView, life int, opp ...protocol.CardView) aiseat.Input {
	t.Helper()
	body := creature(cardID(21), 0, "Centaur", 3, 3, func(c *protocol.CardView) { c.ManaCost = "{2}{R}" })
	v := newView(
		[]protocol.PlayerView{
			newSeat(0, withHand(hold, body), withLife(life)),
			newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4)),
		},
		withBattlefield(append(opp, manaLands(3, 0, 100)...)...),
		withTurn(9, 0, "precombat_main"),
	)
	moves := []legal.Move{passMove(0), castMove(t, 0, body.InstanceID, "Cast Centaur")}
	if hold.TargetMode == "" {
		moves = append(moves, castMove(t, 0, hold.InstanceID, "Cast "+hold.Name))
	}
	return input(0, v, moves...)
}

// An opponent's 12 power at 10 life: the shield's three mana stay open,
// where the bot used to tap out for the creature.
func TestHoldUpKeepsTheShieldOpenWhenAnAttackCouldKill(t *testing.T) {
	giants := []protocol.CardView{creature(cardID(1), 1, "Giant", 6, 6), creature(cardID(2), 1, "Giant", 6, 6)}
	in := holdUpTable(t, shield(cardID(20)), 10, giants...)
	if got := chose(t, in, decide(t, noHoldUpOnly(), in)); got != "Cast Centaur" {
		t.Fatalf("without the hold the heuristic chose %q: the test shows nothing", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" || !strings.HasPrefix(d.Reason, "hold up: 3 mana for Teferi's Protection") {
		t.Errorf("chose %q (%q), want a pass that holds up the shield", got, d.Reason)
	}
}

// At 40 life with no attack that could kill, the creature is worth more
// than the shield's chance of a wipe.
func TestHoldUpDevelopsWhenNothingThreatens(t *testing.T) {
	in := holdUpTable(t, shield(cardID(20)), 40, creature(cardID(1), 1, "Bear", 2, 2))
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Cast Centaur" {
		t.Errorf("chose %q (%q), want the creature", got, d.Reason)
	}
}

// A counterspell is worth its chance of a spell to counter, which three
// opponents with cards make likely, but not more than a 3/3.
func TestHoldUpWeighsACounterspellAgainstTheCreature(t *testing.T) {
	in := holdUpTable(t, counterspell(cardID(20)), 40)
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Cast Centaur" {
		t.Errorf("chose %q (%q), want the creature", got, d.Reason)
	}
}

// With five lands and an opponent's 12/12 at 10 life, the creature
// leaves the counterspell's two mana open: the decision stands.
func TestHoldUpLeavesTheDecisionAloneWhenTheManaStaysOpen(t *testing.T) {
	in := holdUpTable(t, counterspell(cardID(20)), 10, creature(cardID(1), 1, "Giant", 12, 12))
	in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, manaLands(2, 0, 200)...)
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Cast Centaur" || strings.HasPrefix(d.Reason, "hold up") {
		t.Errorf("chose %q (%q), want the creature, which leaves the counterspell's mana", got, d.Reason)
	}
}

func TestBaselineDoesNotHoldUp(t *testing.T) {
	b := heuristic.BaselineConfig()
	if b.HoldUpMana || b.PriceShieldSaves {
		t.Error("BaselineConfig holds up mana or prices shields; it is the pre-S66 heuristic")
	}
	d := heuristic.DefaultConfig()
	if !d.HoldUpMana || !d.PriceShieldSaves {
		t.Error("DefaultConfig does not hold up mana or price shields (#6596)")
	}
}
