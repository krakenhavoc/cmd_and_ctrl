package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #8324, seed 1390100 turn 9: The Command Zone's "other players may put
// their commander from the command zone onto the battlefield". The
// candidates are in the command zone, so no reader knew them, both answers
// scored 0.5 and the first, "choose nothing", stood. With
// PricePutsFromCommandZone the commander is put: it costs nothing, and
// left behind it is castable only for its cost and tax.
func TestTheCommandZonePutsTheBotsCommander(t *testing.T) {
	const choiceID = "choice-command-zone"
	cmdr := creature(cardID(1), 0, "Morska, Undersea Sleuth", 3, 4)
	cmdr.ManaCost = "{2}{G}{U}"
	cmdr.IsCommander = true
	seat := newSeat(0, withHand(land(cardID(2), 0)))
	seat.Command = protocol.ZoneView{Kind: "command", Count: 1, Cards: []protocol.CardView{cmdr}}
	ch := handChoice(choiceID, "The Command Zone — you may put your commander from the command zone onto the battlefield", 0, 1, cmdr)
	ch.ChooseDestination = "battlefield"
	v := newView([]protocol.PlayerView{seat, newSeat(1)},
		withBattlefield(lands(3)...), withChoice(ch))
	in := input(0, v,
		choiceMove(t, 0, choiceID, "choose nothing", ids()),
		choiceMove(t, 0, choiceID, "put Morska", ids(cardID(1))),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "put Morska" {
		t.Fatalf("chose %q, want the commander put onto the battlefield", got)
	}
	off := heuristic.DefaultConfig()
	off.PricePutsFromCommandZone = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "choose nothing" {
		t.Fatalf("PricePutsFromCommandZone off chose %q, want the enumerator's first, choose nothing", got)
	}
}

// Another player's commander in the bot's view is never read as the bot's
// own: the put stays unknown, as before.
func TestTheCommandZonePutReadsOnlyTheBotsOwnCommanders(t *testing.T) {
	const choiceID = "choice-command-zone"
	theirs := creature(cardID(1), 1, "Their Commander", 3, 4)
	theirs.IsCommander = true
	seat := newSeat(0)
	seat.Command = protocol.ZoneView{Kind: "command", Count: 1, Cards: []protocol.CardView{theirs}}
	ch := handChoice(choiceID, "The Command Zone — you may put your commander from the command zone onto the battlefield", 0, 1, theirs)
	ch.ChooseDestination = "battlefield"
	v := newView([]protocol.PlayerView{seat, newSeat(1)}, withBattlefield(lands(3)...), withChoice(ch))
	in := input(0, v,
		choiceMove(t, 0, choiceID, "choose nothing", ids()),
		choiceMove(t, 0, choiceID, "put it", ids(cardID(1))),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "choose nothing" {
		t.Fatalf("chose %q, want the unknown put left to the enumerator's first", got)
	}
}

// #8324, seed 1390004 turn 5: Reality Shaping's "each player may put a
// permanent card from their hand onto the battlefield" now declares its
// destination, so the bot puts its best permanent where all four seats
// chose nothing (heuristic0 declined Chimil, the Inner Sun).
func TestRealityShapingPutsTheBestPermanent(t *testing.T) {
	const choiceID = "choice-reality-shaping"
	big := creature(cardID(1), 0, "Hulking Raptor", 5, 3)
	big.ManaCost = "{2}{G}{G}{G}"
	bear := creature(cardID(2), 0, "Bear", 2, 2)
	bear.ManaCost = "{1}{G}"
	ch := handChoice(choiceID, "Reality Shaping — you may put a permanent card from your hand onto the battlefield", 0, 1, big, bear)
	ch.ChooseDestination = "battlefield"
	v := newView([]protocol.PlayerView{newSeat(0, withHand(big, bear)), newSeat(1)},
		withBattlefield(lands(3)...), withChoice(ch))
	in := input(0, v,
		choiceMove(t, 0, choiceID, "choose nothing", ids()),
		choiceMove(t, 0, choiceID, "put the Bear", ids(cardID(2))),
		choiceMove(t, 0, choiceID, "put the Raptor", ids(cardID(1))),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "put the Raptor" {
		t.Fatalf("chose %q, want the biggest permanent put", got)
	}
}
