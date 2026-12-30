package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestSeenFogAttackReadsNoHiddenCard is #9967 window 2's fair-play line:
// the attack price reads a fog only from seat B's hand, only with
// KnownByYou set, and only for seat B. A library of seen fogs and an
// unseen hand fog that still carries its name and purpose change
// nothing, and the switch off reads none.
func TestSeenFogAttackReadsNoHiddenCard(t *testing.T) {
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
	if st := odlBoard(t, p, 40, hidden, lands...); p.foggedAttack(st, b) {
		t.Fatal("an unseen fog or a library fog was read by the attack price")
	}
	seen := odlSeat{hand: []protocol.CardView{fog("h1", true), {InstanceID: "h2"}}, handCount: 2, libCount: 60}
	st := odlBoard(t, p, 40, seen, lands...)
	if !p.foggedAttack(st, b) {
		t.Fatal("the seen fog with a Plains open was not read by the attack price")
	}
	if p.foggedAttack(st, seatC.String()) || p.foggedAttack(st, seatA.String()) {
		t.Fatal("seat B's fog was read for another seat")
	}
	cfg := DefaultConfig()
	cfg.AttackPriceReadsSeenFog = false
	if off := NewWithConfig(cfg); off.foggedAttack(odlBoard(t, off, 40, seen, lands...), b) {
		t.Fatal("the switch off read the seen fog")
	}
}
