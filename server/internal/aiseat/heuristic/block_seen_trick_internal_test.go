package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_seen_trick_internal_test.go holds Config.BlockTrickReadsSeenHand
// (block_seen_trick.go) to ADR 0247 §3: the trick a block fears is read
// from the attacker's controller's hand as the bot's seat sees it, and
// never from a card it has not seen or from a library.

func seenTrickPump(id string, known bool) protocol.CardView {
	return protocol.CardView{InstanceID: id, Name: "Giant Growth", Owner: seatB.String(), Controller: seatB.String(),
		TypeLine: "Instant", ManaCost: "{G}", KnownByYou: known,
		Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{
			UntilEndOfTurn: targetBenefit, Pump: &protocol.PumpView{Power: 3, Toughness: 3}}}}}
}

func seenTrickForest(id string) protocol.CardView {
	return protocol.CardView{InstanceID: id, Name: "Forest", Owner: seatB.String(), Controller: seatB.String(),
		TypeLine: "Basic Land — Forest", KnownByYou: true,
		ManaAbilities: []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{G}"}}}
}

func TestSeenTrickReadsNoHiddenCard(t *testing.T) {
	p := NewWithConfig(DefaultConfig())
	forest := seenTrickForest("forest")
	// An unseen pump in hand, carried with its name and purpose, and a
	// library full of named pumps.
	var lib []protocol.CardView
	for i := range 10 {
		lib = append(lib, seenTrickPump("lib"+string(rune('a'+i)), true))
	}
	hidden := odlSeat{hand: []protocol.CardView{seenTrickPump("h1", false), {InstanceID: "h2"}}, handCount: 2, library: lib, libCount: 60}
	st := odlBoard(t, p, 40, hidden, forest)
	if pump, none := st.seenTrick(seatB.String()); pump != 0 || none {
		t.Fatalf("unseen hand and library: pump %d, none %v; want 0, false (the board's guess)", pump, none)
	}
	w, s, ok := p.seenTrickWindow(st, seatB.String())
	if w != 1 || s != p.cfg.BlockTrickShare || !ok {
		t.Fatalf("window %d share %.2f ok %v; want the board-only 1, %.2f, true", w, s, ok, p.cfg.BlockTrickShare)
	}
	// The same pump, seen: the window is its power.
	seen := odlSeat{hand: []protocol.CardView{seenTrickPump("h1", true), {InstanceID: "h2"}}, handCount: 2, libCount: 60}
	st = odlBoard(t, p, 40, seen, forest)
	if w, s, ok := p.seenTrickWindow(st, seatB.String()); w != 3 || s != counterKnownShare || !ok {
		t.Fatalf("seen pump: window %d share %.2f ok %v; want 3, %.2f, true", w, s, ok, counterKnownShare)
	}
	// Another seat's view of the card does not count: a pump the bot has
	// seen in seat C's hand says nothing of seat B's.
	if pump, _ := st.seenTrick(seatC.String()); pump != 0 {
		t.Fatalf("seat C: pump %d; want 0", pump)
	}
	// Switched off, the window is the board's.
	off := DefaultConfig()
	off.BlockTrickReadsSeenHand = false
	po := NewWithConfig(off)
	st = odlBoard(t, po, 40, seen, forest)
	if w, s, ok := po.seenTrickWindow(st, seatB.String()); w != 1 || s != off.BlockTrickShare || !ok {
		t.Fatalf("switch off: window %d share %.2f ok %v; want 1, %.2f, true", w, s, ok, off.BlockTrickShare)
	}
}
