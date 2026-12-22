package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counter_puts_test.go is #7203: a counter at an opponent's Overrun is
// priced by the swing it makes, and one at Dread Return by the body it
// returns (counter_puts.go).

func pumpCountersFlat() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.CounterTeamPumps = false
	c.CounterReanimations = false
	return heuristic.NewWithConfig(c)
}

// overrunTable is the instant10 audit's seed 170012, table A, turn 9:
// simic-ramp (seat 1) casts Overrun in its precombat main with six 2/2
// Zombies and a 3/3 able to attack, `sick` more Zombies just made, while
// the bot (esper-control, `life`) has Y'shtola, a 2/4, to block and
// Counterspell with two Islands up.
func overrunTable(t *testing.T, life int, step string) aiseat.Input {
	t.Helper()
	board := []protocol.CardView{
		creature(cardID(40), 0, "Y'shtola, Night's Blessed", 2, 4),
		land(cardID(50), 0), land(cardID(51), 0),
		creature(cardID(60), 1, "Tatyova, Benthic Druid", 3, 3),
	}
	for i := 0; i < 6; i++ {
		board = append(board, asToken(creature(cardID(70+i), 1, "Zombie", 2, 2)))
	}
	overrun := spell(cardID(30), 1, "Overrun", "{2}{G}{G}{G}")
	overrun.TypeLine = "Sorcery"
	overrun.Purpose = &protocol.PurposeView{TeamPump: &protocol.PumpView{Power: 3, Toughness: 3, Keywords: []string{"trample"}}}
	counter := spell(cardID(2), 0, "Counterspell", "{U}{U}")
	item := protocol.StackItemView{ID: overrun.InstanceID, Kind: "spell", Controller: overrun.Controller, SourceCardID: overrun.InstanceID}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(life), withHand(counter)), newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4))},
		withBattlefield(board...),
		withStack(overrun), withStackItems(item),
		withTurn(9, 1, step),
	)
	return input(0, v, passMove(0), castMove(t, 0, counter.InstanceID, "Counter it", cardTarget(overrun.InstanceID)))
}

// Overrun makes seven attackers 5/5 tramplers into one 2/4: the swing
// kills the bot at 23, where without the pump it dealt about 15. Priced
// at its mana value the counter was under the bar and the bot died.
func TestCounterspellAnswersALethalOverrun(t *testing.T) {
	in := overrunTable(t, 23, "precombat_main")
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Counter it" {
		t.Fatalf("lethal Overrun: the heuristic chose %q, want the counter", got)
	}
	if got := chose(t, in, decide(t, pumpCountersFlat(), in)); got != "Pass priority" {
		t.Errorf("with CounterTeamPumps off it chose %q, want the pass that was the miss", got)
	}
}

// After combat the pump makes no attack this turn: it is the sorcery it
// was, and the counter waits.
func TestCounterspellLetsAnOverrunAfterCombatGo(t *testing.T) {
	in := overrunTable(t, 23, "postcombat_main")
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("Overrun after combat: the heuristic chose %q, want the pass", got)
	}
}

// dreadReturnTable is the audit's seed 170013, table A, turn 5:
// mono-black-aristocrats (seat 1) casts Dread Return at Sheoldred, the
// Apocalypse in its graveyard (`reanimates` false: an undeclared return,
// priced as before), and the bot holds Mana Drain with two Islands up.
func dreadReturnTable(t *testing.T, reanimates bool) aiseat.Input {
	t.Helper()
	sheoldred := creature(cardID(31), 1, "Sheoldred, the Apocalypse", 4, 5, keywords("deathtouch"))
	sheoldred.ManaCost = "{2}{B}{B}"
	sheoldred.TypeLine = "Legendary Creature — Phyrexian Praetor"
	dread := spell(cardID(30), 1, "Dread Return", "{2}{B}{B}")
	dread.TypeLine = "Sorcery"
	if reanimates {
		dread.Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Reanimates: true}}}
	}
	drain := spell(cardID(2), 0, "Mana Drain", "{U}{U}")
	item := protocol.StackItemView{ID: dread.InstanceID, Kind: "spell", Controller: dread.Controller, SourceCardID: dread.InstanceID,
		Targets: []protocol.TargetRefView{{Kind: "card", ID: sheoldred.InstanceID}}}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(30), withHand(drain)), newSeat(1, withHandCount(4), withGraveyard(sheoldred)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4))},
		withBattlefield(land(cardID(50), 0), land(cardID(51), 0), creature(cardID(60), 1, "Carrion Feeder", 1, 1)),
		withStack(dread), withStackItems(item),
		withTurn(5, 1, "precombat_main"),
	)
	return input(0, v, passMove(0), castMove(t, 0, drain.InstanceID, "Drain it", cardTarget(dread.InstanceID)))
}

// Dread Return puts a Sheoldred on the table: the counter is priced as
// it would be at Sheoldred's own cast, not at four mana of sorcery.
func TestManaDrainAnswersDreadReturnOnSheoldred(t *testing.T) {
	in := dreadReturnTable(t, true)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Drain it" {
		t.Fatalf("Dread Return on Sheoldred: the heuristic chose %q, want the counter", got)
	}
	if got := chose(t, in, decide(t, pumpCountersFlat(), in)); got != "Pass priority" {
		t.Errorf("with CounterReanimations off it chose %q, want the pass that was the miss", got)
	}
}

// Without a declared reanimation the spell is read as before.
func TestManaDrainReadsAnUndeclaredReturnAsBefore(t *testing.T) {
	in := dreadReturnTable(t, false)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("undeclared Dread Return: the heuristic chose %q, want the pass", got)
	}
}
