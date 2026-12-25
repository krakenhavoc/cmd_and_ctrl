package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// shield_exile_test.go is Config.ShieldSkipsExile (shield_save.go, #8046).

func maneuver(id string) protocol.CardView {
	c := spell(id, 0, "Flawless Maneuver", "{2}{W}")
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"survive"}}
	return c
}

// shieldUnder is the bot's 5/5 under an opponent's targeted spell, three
// Plains open and Flawless Maneuver in hand.
func shieldUnder(t *testing.T, exiles bool) (protocol.GameView, protocol.CardView) {
	t.Helper()
	angel := creature(cardID(1), 0, "Serra Angel", 5, 5)
	kill, item := removal(1, cardID(9), cardID(1))
	if exiles {
		kill.Name = "Swords to Plowshares"
		kill.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}, RemovesByExile: true}
	}
	shield := maneuver(cardID(20))
	v := respond([]protocol.CardView{angel,
		manaLand(cardID(2), 0, "Plains", "Basic Land — Plains", "{W}"),
		manaLand(cardID(3), 0, "Plains", "Basic Land — Plains", "{W}"),
		manaLand(cardID(4), 0, "Plains", "Basic Land — Plains", "{W}"),
	}, kill, item)
	v.Seats[0].Hand = protocol.ZoneView{Kind: "hand", Owner: v.Seats[0].ID, Count: 1, Cards: []protocol.CardView{shield}}
	return v, shield
}

// Flawless Maneuver's indestructible saves nothing from Swords to
// Plowshares (seed 8300102: Utter End at Aurelia), and still answers a
// Murder.
func TestIndestructibleShieldDoesNotAnswerAnExile(t *testing.T) {
	const cast = "Cast Flawless Maneuver"
	off := withConfig(func(c *heuristic.Config) { c.ShieldSkipsExile = false })
	v, _ := shieldUnder(t, true)
	in := input(0, v, passMove(0), castMove(t, 0, cardID(20), cast))
	if got := chose(t, in, decide(t, off, in)); got != cast {
		t.Fatalf("with ShieldSkipsExile off chose %q: the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("under an exile chose %q, want the shield kept", got)
	}
	v, _ = shieldUnder(t, false)
	in = input(0, v, passMove(0), castMove(t, 0, cardID(20), cast))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != cast {
		t.Errorf("under a Murder chose %q, want the shield cast", got)
	}
}

// Teferi's Protection also declares `protect`, so it still answers an exile.
func TestProtectShieldStillAnswersAnExile(t *testing.T) {
	v, _ := shieldUnder(t, true)
	tp := shield(cardID(21))
	tp.ManaCost = "{2}{W}"
	v.Seats[0].Hand.Cards = []protocol.CardView{tp}
	in := input(0, v, passMove(0), castMove(t, 0, cardID(21), "Cast Teferi's Protection"))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Teferi's Protection" {
		t.Errorf("under an exile chose %q, want Teferi's Protection", got)
	}
}

func TestShieldSkipsExileIsOffInBaselineConfig(t *testing.T) {
	if heuristic.BaselineConfig().ShieldSkipsExile || !heuristic.DefaultConfig().ShieldSkipsExile {
		t.Error("ShieldSkipsExile: want on in DefaultConfig and off in BaselineConfig")
	}
}
