package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// hold_keep_colours_test.go is #10205's Config.HoldKeepsHeldColours
// (hold_keep_colours.go).

func noHeldColours() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.HoldKeepsHeldColours = false
	return heuristic.NewWithConfig(c)
}

// reckonerTable is judged145's Two-Headed Giant seed 14510501, turn 5,
// seq 511, cut down: the bot's own main phase on Rootbound Crag, Forest,
// two Mountains, a Plains and Labyrinth of Skophos, with Swords to
// Plowshares held for Eldrazi Displacer, Boros Reckoner, Stalking Leonin
// and Lifecrafter's Bestiary in hand. Reckoner is a 2/2 here so it
// prices under Leonin, as it did in the game (3.61, against 5.11 for
// Leonin and the Bestiary).
func reckonerTable(t *testing.T) aiseat.Input {
	t.Helper()
	displacer := creature(cardID(1), 1, "Eldrazi Displacer", 3, 3)
	satya := creature(cardID(2), 1, "Satya, Aetherflux Genius", 3, 5)
	swords := spell(cardID(20), 0, "Swords to Plowshares", "{W}")
	swords.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	reckoner := creature(cardID(21), 0, "Boros Reckoner", 2, 2)
	reckoner.ManaCost = "{R/W}{R/W}{R/W}"
	leonin := creature(cardID(22), 0, "Stalking Leonin", 3, 3)
	leonin.ManaCost = "{2}{W}"
	bestiary := spell(cardID(23), 0, "Lifecrafter's Bestiary", "{3}")
	bestiary.TypeLine = "Artifact"
	bf := []protocol.CardView{displacer, satya,
		dualLand(cardID(100), 0, "Rootbound Crag", "R", "G"),
		manaLand(cardID(101), 0, "Forest", "Basic Land — Forest", "{G}"),
		manaLand(cardID(102), 0, "Mountain", "Basic Land — Mountain", "{R}"),
		manaLand(cardID(103), 0, "Plains", "Basic Land — Plains", "{W}"),
		manaLand(cardID(104), 0, "Mountain", "Basic Land — Mountain", "{R}"),
		manaLand(cardID(105), 0, "Labyrinth of Skophos", "Land", "{C}"),
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(16), withHand(swords, reckoner, leonin, bestiary)), newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4))},
		withBattlefield(bf...),
		withTurn(5, 0, "precombat_main"),
	)
	return input(0, v, passMove(0),
		castMove(t, 0, cardID(20), "Swords the Displacer", cardTarget(displacer.InstanceID)),
		castMove(t, 0, cardID(21), "Cast Boros Reckoner"),
		castMove(t, 0, cardID(22), "Cast Stalking Leonin"),
		castMove(t, 0, cardID(23), "Cast Lifecrafter's Bestiary"))
}

// The bot cast Stalking Leonin and the Bestiary and tapped out; Swords
// stayed in hand and the team died the next turn. Boros Reckoner paid
// with the Crag and the Mountains keeps the Plains for Swords.
func TestAHybridCastKeepsTheHeldAnswersColour(t *testing.T) {
	in := reckonerTable(t)
	got := chose(t, in, decide(t, heuristic.New(), in))
	if got != "Cast Boros Reckoner" && got != "Swords the Displacer" {
		t.Errorf("chose %q, want Boros Reckoner with Swords held, or Swords now", got)
	}
	if got := chose(t, in, decide(t, noHeldColours(), in)); got == "Cast Boros Reckoner" || got == "Swords the Displacer" {
		t.Errorf("with HoldKeepsHeldColours off chose %q; the test no longer shows the difference", got)
	}
}
