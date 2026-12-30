package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// hand_mill_answer_test.go covers Config.AnswerHandMill (#10318): an
// opponent's Folio of Fancies that decks the bot soon is worth answering.

// folioAnswerWindow is the bot's main phase, at `library` cards and a
// hand of `hand` (no maximum hand size, as group-hug's table gives it),
// with a Disenchant that can take seat 1's Folio of Fancies or seat 2's
// Wurmcoil Engine. It returns the pick with the knob on and off.
func folioAnswerWindow(t *testing.T, library, hand int) (on, off string) {
	t.Helper()
	dis := spell(cardID(1), 0, "Disenchant", "{1}{W}")
	f := folio(1)
	wurm := creature(cardID(31), 2, "Wurmcoil Engine", 6, 6)
	wurm.TypeLine = "Artifact Creature — Phyrexian Wurm"
	wurm.ManaCost = "{6}"
	me := newSeat(0, withLibraryCount(library))
	me.Hand = protocol.ZoneView{Kind: "hand", Owner: me.ID, Count: hand, Cards: []protocol.CardView{dis}}
	me.MaxHandSize = -1
	v := newView([]protocol.PlayerView{me, newSeat(1), newSeat(2), newSeat(3)},
		withTurn(8, 0, "precombat_main"), withBattlefield(append(lands(2), f, wurm)...))
	in := input(0, v, passMove(0),
		castMove(t, 0, dis.InstanceID, "Cast Disenchant targeting Folio", cardTarget(f.InstanceID)),
		castMove(t, 0, dis.InstanceID, "Cast Disenchant targeting Wurmcoil Engine", cardTarget(wurm.InstanceID)))
	cfg := heuristic.DefaultConfig()
	cfg.AnswerHandMill = false
	return chose(t, in, decide(t, heuristic.New(), in)), chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

// At 20 cards and a hand of 9 the Folio's next two activations empty the
// library: it is the target, over a Wurmcoil the knob off prefers.
func TestAFolioThatDecksTheBotSoonIsAnswered(t *testing.T) {
	on, off := folioAnswerWindow(t, 20, 9)
	if on != "Cast Disenchant targeting Folio" {
		t.Errorf("library 20, hand 9: chose %q, want the Folio", on)
	}
	if off == on {
		t.Errorf("knob off also chose %q; the test no longer shows the difference", off)
	}
}

// With one card in hand (the Disenchant) the Folio takes one card a
// round: it is priced as before and the Wurmcoil stays the target.
func TestAFolioOverASmallHandIsLeft(t *testing.T) {
	if on, off := folioAnswerWindow(t, 60, 1); on != off {
		t.Errorf("library 60, hand 1: chose %q, knob off %q; want the same pick", on, off)
	}
}

// The bot's own Folio is never lifted: its mill takes the opponents'
// cards, not the bot's.
func TestTheBotsOwnFolioIsNotAnswered(t *testing.T) {
	dis := spell(cardID(1), 0, "Disenchant", "{1}{W}")
	f := folio(0)
	me := newSeat(0, withLibraryCount(10))
	me.Hand = protocol.ZoneView{Kind: "hand", Owner: me.ID, Count: 12, Cards: []protocol.CardView{dis}}
	me.MaxHandSize = -1
	v := newView([]protocol.PlayerView{me, newSeat(1)}, withTurn(8, 0, "precombat_main"), withBattlefield(append(lands(2), f)...))
	in := input(0, v, passMove(0), castMove(t, 0, dis.InstanceID, "Cast Disenchant targeting Folio", cardTarget(f.InstanceID)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == "Cast Disenchant targeting Folio" {
		t.Errorf("own Folio: chose %q, want it kept", got)
	}
}
