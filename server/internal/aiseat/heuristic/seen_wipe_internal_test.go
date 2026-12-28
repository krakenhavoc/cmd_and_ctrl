package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// seen_wipe_internal_test.go holds Config.ShieldHoldReadsSeenWipe and
// Config.CastReadsSeenWipe (seen_wipe.go) to ADR 0247 §3: the wipe they
// fear is read from an opponent's hand as the bot's seat sees it, and
// never from a card it has not seen, a library, or another seat's hand.

func seenWipeWrath(id, seat string, known bool) protocol.CardView {
	return protocol.CardView{InstanceID: id, Name: "Wrath of God", Owner: seat, Controller: seat,
		TypeLine: "Sorcery", ManaCost: "{2}{W}{W}", KnownByYou: known,
		Purpose: &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "destroy"}}}
}

func seenWipePlainsIn(seat string, n int) []protocol.CardView {
	out := make([]protocol.CardView, n)
	for i := range out {
		out[i] = protocol.CardView{InstanceID: seat + "-plains-" + string(rune('a'+i)), Name: "Plains",
			Owner: seat, Controller: seat, TypeLine: "Basic Land — Plains", KnownByYou: true,
			ManaAbilities: []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{W}"}}}
	}
	return out
}

func TestSeenWipeReadsNoHiddenCard(t *testing.T) {
	p := NewWithConfig(DefaultConfig())
	b := seatB.String()
	lands := seenWipePlainsIn(b, 4)
	centaur := protocol.CardView{InstanceID: "centaur", Name: "Centaur", Owner: seatA.String(),
		TypeLine: "Creature — Centaur", ManaCost: "{2}{R}", Power: 3, Toughness: 3, KnownByYou: true}

	// An unseen Wrath in hand, carried with its name and purpose, and a
	// library of named Wraths: no wipe is read, and the hand of three
	// reads the flat chance.
	var lib []protocol.CardView
	for i := range 10 {
		lib = append(lib, seenWipeWrath("lib"+string(rune('a'+i)), b, true))
	}
	hidden := odlSeat{hand: []protocol.CardView{seenWipeWrath("h1", b, false), {InstanceID: "h2"}, {InstanceID: "h3"}},
		handCount: 3, library: lib, libCount: 60}
	st := odlBoard(t, p, 40, hidden, lands...)
	if sw, _ := st.seenWipe(b); sw != nil {
		t.Fatal("an unseen Wrath or a library Wrath was read as seen")
	}
	if got := st.seenWipeHoldChance(st.evals[b]); got != holdWipeChance {
		t.Fatalf("unseen hand of three: chance %.2f, want the flat %.2f", got, holdWipeChance)
	}
	if got := p.seenWipeCastCost(st, &centaur); got != 0 {
		t.Fatalf("unseen hand: cast cost %.2f, want 0", got)
	}

	// The same Wrath, seen: it is read, and the Centaur's cast pays for it.
	seen := odlSeat{hand: []protocol.CardView{seenWipeWrath("h1", b, true), {InstanceID: "h2"}, {InstanceID: "h3"}},
		handCount: 3, libCount: 60}
	st = odlBoard(t, p, 40, seen, lands...)
	if got := st.seenWipeHoldChance(st.evals[b]); got != seenWipeShare {
		t.Fatalf("seen Wrath: chance %.2f, want %.2f", got, seenWipeShare)
	}
	if got := p.seenWipeCastCost(st, &centaur); got <= 0 {
		t.Fatalf("seen Wrath: cast cost %.2f, want more than 0", got)
	}
	// A Wrath the bot has seen in seat B's hand says nothing of seat C's.
	if sw, _ := st.seenWipe(seatC.String()); sw != nil {
		t.Fatal("seat C read seat B's Wrath")
	}
	// The bot's own hand is not an opponent's.
	if sw, _ := st.seenWipe(seatA.String()); sw != nil {
		t.Fatal("the bot's own seat was read as an opponent's")
	}

	// Switched off, the cast pays nothing.
	off := DefaultConfig()
	off.CastReadsSeenWipe = false
	po := NewWithConfig(off)
	st = odlBoard(t, po, 40, seen, lands...)
	if got := po.seenWipeCastCost(st, &centaur); got != 0 {
		t.Fatalf("switch off: cast cost %.2f, want 0", got)
	}
}

func TestSeenFogReadsNoHiddenCard(t *testing.T) {
	p := NewWithConfig(DefaultConfig())
	b := seatB.String()
	fog := func(id string, known bool) protocol.CardView {
		return protocol.CardView{InstanceID: id, Name: "Holy Day", Owner: b, Controller: b,
			TypeLine: "Instant", ManaCost: "{W}", KnownByYou: known,
			Purpose: &protocol.PurposeView{Answers: &[]string{"prevent"}}}
	}
	lands := seenWipePlainsIn(b, 1)
	var lib []protocol.CardView
	for i := range 10 {
		lib = append(lib, fog("lib"+string(rune('a'+i)), true))
	}
	hidden := odlSeat{hand: []protocol.CardView{fog("h1", false), {InstanceID: "h2"}}, handCount: 2, library: lib, libCount: 60}
	if st := odlBoard(t, p, 40, hidden, lands...); st.seenFog(b) {
		t.Fatal("an unseen fog or a library fog was read as seen")
	}
	seen := odlSeat{hand: []protocol.CardView{fog("h1", true), {InstanceID: "h2"}}, handCount: 2, libCount: 60}
	st := odlBoard(t, p, 40, seen, lands...)
	if !st.seenFog(b) {
		t.Fatal("the seen fog with a Plains open was not read")
	}
	if st.seenFog(seatC.String()) || st.seenFog(seatA.String()) {
		t.Fatal("seat B's fog was read for another seat")
	}
}
