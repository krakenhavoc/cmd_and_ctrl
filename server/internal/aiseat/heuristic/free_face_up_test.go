package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #6764, round 13: Zimone, Mystery Unraveler's second landfall asks
// "you may turn a permanent you control face up", for free. The bot chose
// nothing 8 of 8 times. It now turns its manifested creature up, and with
// the switch off it still chooses nothing, so the test shows the
// difference.
func TestZimoneTurnsTheManifestFaceUp(t *testing.T) {
	zimone := creature(cardID(1), 0, "Zimone, Mystery Unraveler", 3, 3)
	manifest := creature(cardID(2), 0, "Hauntwoods Shrieker", 2, 2, func(c *protocol.CardView) {
		c.FaceDown, c.FaceVisible, c.FaceDownKind = true, true, "manifested"
		c.ManaCost = "{1}{G}{G}"
	})
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(zimone, manifest),
		withTurn(6, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "zimone", Kind: "own_permanents", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
			Source: zimone.InstanceID, Reason: "Zimone — you may turn a permanent you control face up",
			Options: []protocol.CardView{manifest}, ChooseMax: 1,
		}))
	in := input(0, v,
		choiceMove(t, 0, "zimone", "choose nothing", map[string]any{}),
		choiceMove(t, 0, "zimone", "turn it up", map[string]any{"card_ids": []string{manifest.InstanceID}}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "turn it up" {
		t.Errorf("the heuristic chose %q, want the manifest turned face up", got)
	}
	off := heuristic.DefaultConfig()
	off.PriceFreeFaceUp = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "choose nothing" {
		t.Errorf("with PriceFreeFaceUp off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// #10386 (seed 23502000, turn 35): Steelbane Hydra lay face down as
// Yedora, Grave Gardener's Forest land. Turned up through Zimone it is a
// 0/0 (turning face up adds no counters, CR 708.8) and dies at once
// (CR 704.5f); Yedora returned it face down, its landfall asked again,
// and the bot flipped it 26 times in one turn. The flip into a 0/0 now
// loses to "choose nothing", and with FaceUpDeathIsLoss off the old
// flip comes back. A listed 1/1 face under the same land still lives
// (it has no CR 708.2a 2/2 to take away), so it is still turned up.
func TestZimoneDoesNotTurnAZeroZeroForestUp(t *testing.T) {
	zimone := creature(cardID(1), 0, "Zimone, Mystery Unraveler", 3, 3)
	pos := func(face protocol.FaceUpView) aiseat.Input {
		forest := creature(cardID(2), 0, "Forest", 0, 0, func(c *protocol.CardView) {
			c.FaceDown, c.FaceVisible, c.FaceDownKind = true, true, "turned"
			c.TypeLine = "Land — Forest"
			c.ManaCost = "{X}{G}{G}"
			c.FaceUp = &face
		})
		v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
			withBattlefield(zimone, forest),
			withTurn(35, 0, "precombat_main"),
			withChoice(protocol.PendingChoiceView{
				ID: "zimone", Kind: "own_permanents", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
				Source: zimone.InstanceID, Reason: "Zimone — you may turn a permanent you control face up",
				Options: []protocol.CardView{forest}, ChooseMax: 1,
			}))
		return input(0, v,
			choiceMove(t, 0, "zimone", "choose nothing", map[string]any{}),
			choiceMove(t, 0, "zimone", "turn it up", map[string]any{"card_ids": []string{forest.InstanceID}}),
		)
	}
	hydra := pos(protocol.FaceUpView{Name: "Steelbane Hydra", TypeLine: "Creature — Turtle Hydra", Colors: []string{"G"}})
	if got := chose(t, hydra, decide(t, heuristic.New(), hydra)); got != "choose nothing" {
		t.Errorf("the heuristic chose %q, want the 0/0 Hydra left face down", got)
	}
	off := heuristic.DefaultConfig()
	off.FaceUpDeathIsLoss = false
	if got := chose(t, hydra, decide(t, heuristic.NewWithConfig(off), hydra)); got != "turn it up" {
		t.Errorf("with FaceUpDeathIsLoss off the heuristic chose %q; the test no longer shows the difference", got)
	}
	for _, face := range []protocol.FaceUpView{
		{Name: "Llanowar Elves", TypeLine: "Creature — Elf Druid", Colors: []string{"G"}, Power: 1, Toughness: 1},
		{Name: "Grizzly Bears", TypeLine: "Creature — Bear", Colors: []string{"G"}, Power: 2, Toughness: 2},
	} {
		in := pos(face)
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != "turn it up" {
			t.Errorf("%s under a Forest land: chose %q, want it turned up", face.Name, got)
		}
	}
}
