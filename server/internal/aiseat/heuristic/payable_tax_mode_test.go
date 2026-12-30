package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// payable_tax_mode_test.go is #9119's Config.PayUnlessModeReadsOpenMana:
// a modal spell's pay-unless counter mode (Mystic Confluence's "counter
// target spell unless its controller pays {3}") is priced at nothing
// while the countered spell's controller can pay.

// confluenceModes is Mystic Confluence's modes as the wire carries them,
// the counter mode declaring its tax (declared is false for the view
// before #9119, which declared nothing on that mode).
func confluenceModes(declared bool) *protocol.ModeSpecView {
	counter := protocol.ModeOptionView{Label: "Counter target spell unless its controller pays {3}."}
	if declared {
		counter.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}, CounterUnlessPays: 3}
	}
	return &protocol.ModeSpecView{Min: 3, Max: 3, Repeatable: true, Options: []protocol.ModeOptionView{
		counter,
		{Label: "Return target creature to its owner's hand.", Purpose: &protocol.PurposeView{Answers: &[]string{"remove"}}},
		{Label: "Draw a card.", Purpose: &protocol.PurposeView{Draws: 1, Answers: &[]string{"value"}}},
	}}
}

// wurmConfluenceTable is seat 1 casting Wurmcoil Engine with `open` of its
// nine lands untapped, the bot holding Mystic Confluence with five
// Islands, and every opponent holding cards. The bot may counter once and
// draw twice, counter three times, or draw three.
func wurmConfluenceTable(t *testing.T, open int, declared bool) aiseat.Input {
	t.Helper()
	wurm := creature(cardID(30), 1, "Wurmcoil Engine", 6, 6, keywords("lifelink", "deathtouch"))
	wurm.ManaCost = "{6}"
	wurm.TypeLine = "Artifact Creature — Phyrexian Wurm"
	id := cardID(1)
	c := spell(id, 0, "Mystic Confluence", "{3}{U}{U}")
	c.TypeLine = "Instant"
	c.Modes = confluenceModes(declared)
	item := protocol.StackItemView{ID: "item-wurm", Kind: "spell", Controller: wurm.Controller, SourceCardID: wurm.InstanceID}
	theirs := manaLands(9, 1, 200)
	for i := open; i < len(theirs); i++ {
		theirs[i].Tapped = true
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(c)), newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4))},
		withBattlefield(append(manaLands(5, 0, 100), theirs...)...),
		withStack(wurm), withStackItems(item),
		withTurn(5, 1, "precombat_main"),
	)
	cast := func(label string, modes []int, counters int) legal.Move {
		m := castMove(t, 0, id, label)
		targets := []map[string]any{}
		for i := range counters {
			targets = append(targets, map[string]any{"kind": "card", "id": wurm.InstanceID, "mode": i})
		}
		m.Params = mustJSON(t, map[string]any{"instance_id": id, "from_zone": "hand", "modes": modes, "targets": targets})
		return m
	}
	return input(0, v, passMove(0),
		cast("Counter it and draw two", []int{0, 2, 2}, 1),
		cast("Counter it three times", []int{0, 0, 0}, 3),
		cast("Draw three", []int{2, 2, 2}, 0))
}

func withoutPayUnlessModeReadsOpenMana() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PayUnlessModeReadsOpenMana = false
	return heuristic.NewWithConfig(c)
}

// judged113 seed 11130200 round 10: Mystic Confluence as one counter and
// two draws (+6.45) at a caster with three open, who paid. With the
// caster on two open the single counter still stops the Wurmcoil.
func TestConfluenceCounterModeReadsTheCastersOpenMana9119(t *testing.T) {
	in := wurmConfluenceTable(t, 2, true)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Counter it and draw two" {
		t.Fatalf("with the caster on two open the heuristic chose %q, want one counter and two draws; the test no longer shows the difference", got)
	}
	in = wurmConfluenceTable(t, 3, true)
	once := rankValue(t, heuristic.New(), in, "Counter it and draw two")
	draws := rankValue(t, heuristic.New(), in, "Draw three")
	if once >= draws {
		t.Errorf("with the caster on three open one counter and two draws priced %.2f, drawing three %.2f; the counter mode should add nothing", once, draws)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == "Counter it and draw two" {
		t.Errorf("with the caster on three open the heuristic chose %q", got)
	}
	if got := chose(t, in, decide(t, withoutPayUnlessModeReadsOpenMana(), in)); got != "Counter it and draw two" {
		t.Errorf("with PayUnlessModeReadsOpenMana off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// Each occurrence of the mode asks for its own {3}: three counters at one
// spell ask for {9}, which a caster on three open can't pay, so the triple
// counter is still a counter there, and is priced as one.
func TestConfluenceTaxesAddUp9119(t *testing.T) {
	in := wurmConfluenceTable(t, 3, true)
	thrice := rankValue(t, heuristic.New(), in, "Counter it three times")
	if off := rankValue(t, withoutPayUnlessModeReadsOpenMana(), in, "Counter it three times"); thrice != off {
		t.Errorf("three counters at a caster on three open priced %.2f, %.2f with the switch off; {9} can't be paid", thrice, off)
	}
	// With all nine open the caster pays all three, and the cast is
	// declined.
	in = wurmConfluenceTable(t, 9, true)
	if v := rankValue(t, heuristic.New(), in, "Counter it three times"); v >= 0 {
		t.Errorf("three counters at a caster on nine open priced %.2f, want below passing", v)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == "Counter it three times" || got == "Counter it and draw two" {
		t.Errorf("with the caster on nine open the heuristic chose %q", got)
	}
}

// Declaring the tax changes nothing while the caster can't pay: the
// counter mode is priced as it was when it declared nothing.
func TestConfluenceDeclaredTaxPricesAsBeforeAtACasterWhoCantPay9119(t *testing.T) {
	for _, label := range []string{"Counter it and draw two", "Counter it three times", "Draw three"} {
		was := rankValue(t, heuristic.New(), wurmConfluenceTable(t, 2, false), label)
		now := rankValue(t, heuristic.New(), wurmConfluenceTable(t, 2, true), label)
		if was != now {
			t.Errorf("%s: priced %.2f with the tax declared, %.2f undeclared", label, now, was)
		}
	}
}
