package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// self_sacrifice_doom_test.go is #7963's Config.StackSelfSacrifice.

func noStackSelfSacrifice() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.StackSelfSacrifice = false
	return heuristic.NewWithConfig(c)
}

// selfSacrificeWindow is judged63's seed 6300001 T9 window: seat 1's
// upkeep, its own Eldrazi Monument trigger on the stack, and the bot
// holding Assassin's Trophy. kind "monument" gives seat 1 no creature
// unless withCreature; kind "fading" is a Fading creature's trigger with
// fade counters left.
func selfSacrificeWindow(t *testing.T, kind string, withCreature bool, fade int) aiseat.Input {
	t.Helper()
	var target protocol.CardView
	var item protocol.StackItemView
	switch kind {
	case "monument":
		target = artifact(cardID(1), 1, "Eldrazi Monument")
		target.ManaAbilities = nil
		target.ManaCost = "{5}"
		target.Purpose = &protocol.PurposeView{UpkeepSacrificesSelfWithoutCreature: true}
		item = protocol.StackItemView{ID: "item-monument", Kind: "triggered", SourceCardID: target.InstanceID,
			Label:       "Eldrazi Monument — sacrifice a creature; if you can't, sacrifice this artifact",
			AbilityText: "At the beginning of your upkeep, sacrifice a creature. If you can't, sacrifice this artifact."}
	case "fading":
		target = creature(cardID(1), 1, "Blastoderm", 5, 5)
		target.ManaCost = "{2}{G}{G}"
		target.Counters = map[string]int{"fade": fade}
		item = protocol.StackItemView{ID: "item-fading", Kind: "triggered", SourceCardID: target.InstanceID,
			Label: "Fading — remove a fade counter from it; if you can't, sacrifice it"}
	}
	item.Controller, item.Owner = seatID(1).String(), seatID(1).String()
	trophy := spell(cardID(20), 0, "Assassin's Trophy", "{B}{G}")
	trophy.TypeLine = "Instant"
	trophy.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	board := append([]protocol.CardView{target}, manaLands(2, 0, 100)...)
	if withCreature {
		board = append(board, creature(cardID(2), 1, "Llanowar Elves", 1, 1))
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(trophy)), newSeat(1), newSeat(2)},
		withBattlefield(board...),
		withStackItems(item),
		withTurn(9, 1, "upkeep"),
	)
	return input(0, v, passMove(0),
		castMove(t, 0, trophy.InstanceID, "Cast Assassin's Trophy targeting "+target.Name, cardTarget(target.InstanceID)))
}

// The bot keeps its removal when the Monument's own trigger sacrifices
// it. (A Fading creature in its upkeep is not answered either way; the
// reader's counter half is in self_sacrifice_doom_internal_test.go.)
func TestNoRemovalAtAPermanentItsOwnTriggerSacrifices(t *testing.T) {
	for _, kind := range []string{"monument"} {
		t.Run(kind, func(t *testing.T) {
			in := selfSacrificeWindow(t, kind, false, 0)
			if got := chose(t, in, decide(t, noStackSelfSacrifice(), in)); got == "Pass priority" {
				t.Fatalf("with the switch off the heuristic passed; the test shows nothing")
			}
			d := decide(t, heuristic.New(), in)
			if got := chose(t, in, d); got != "Pass priority" {
				t.Errorf("chose %q (%q), want the Trophy kept", got, d.Reason)
			}
		})
	}
	if heuristic.BaselineConfig().StackSelfSacrifice {
		t.Fatal("baseline must read the stack as before")
	}
}

// When the controller can pay (a creature to sacrifice, a fade counter
// to remove) the permanent stays, so the pick is priced as before.
func TestRemovalStillAnswersAPermanentWhoseTriggerCanBePaid(t *testing.T) {
	for _, tc := range []struct {
		name         string
		kind         string
		withCreature bool
		fade         int
	}{
		{"monument with a creature", "monument", true, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := selfSacrificeWindow(t, tc.kind, tc.withCreature, tc.fade)
			on := chose(t, in, decide(t, heuristic.New(), in))
			off := chose(t, in, decide(t, noStackSelfSacrifice(), in))
			if on != off {
				t.Errorf("chose %q, want %q as with the switch off", on, off)
			}
			if on == "Pass priority" {
				t.Errorf("the Trophy was kept; the test shows nothing")
			}
		})
	}
}
