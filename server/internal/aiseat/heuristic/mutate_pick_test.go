package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// mutate_pick_test.go is Config.PriceMutateOverUnder (mutate_pick.go,
// #8569): data116's seed 11600903, turn 11, put Llanowar Elves over
// Trostani, Selesnya's Voice, so the bot's commander became a 1/1.

// mutateView is the bot's mutating spell top on the stack, aimed at its
// own host, and the over/under question for it.
func mutateView(top, host protocol.CardView, extra ...protocol.CardView) protocol.GameView {
	return newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(append([]protocol.CardView{host}, append(extra, ownIslands(100, 4)...)...)...),
		withTurn(11, 0, "precombat_main"),
		withStack(top),
		withStackItems(protocol.StackItemView{
			ID: "item-" + top.InstanceID, Kind: "spell", Controller: seatID(0).String(), Owner: seatID(0).String(),
			SourceCardID: top.InstanceID, Targets: []protocol.TargetRefView{{Kind: "card", ID: host.InstanceID}},
		}),
		withChoice(protocol.PendingChoiceView{
			ID: "mutate", Kind: "option_pick", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
			Source: top.InstanceID,
			Reason: "Mutate: put " + top.Name + " over or under " + host.Name + "?",
			PickOptions: []protocol.PickOptionView{
				{Label: "Over: the creature becomes " + top.Name + " plus all abilities from under it"},
				{Label: "Under: the creature stays " + host.Name + " and gains " + top.Name + "'s abilities"},
			},
		}))
}

func mutateAnswers(t *testing.T, v protocol.GameView) (now, off string) {
	t.Helper()
	in := input(0, v,
		choiceMove(t, 0, "mutate", "over", map[string]any{"option_index": 0}),
		choiceMove(t, 0, "mutate", "under", map[string]any{"option_index": 1}),
	)
	old := withConfig(func(c *heuristic.Config) { c.PriceMutateOverUnder = false })
	return chose(t, in, decide(t, heuristic.New(), in)), chose(t, in, decide(t, old, in))
}

// The seed-11600903 board: a 1/1 goes under the 2/5 commander. With the
// switch off it goes over, as it did in the game.
func TestMutateSmallCardGoesUnderTheBiggerHost(t *testing.T) {
	elves := creature(cardID(1), 0, "Llanowar Elves", 1, 1)
	elves.TypeLine = "Creature — Elf Druid"
	trostani := creature(cardID(2), 0, "Trostani, Selesnya's Voice", 2, 5)
	trostani.TypeLine = "Legendary Creature — Dryad"
	trostani.IsCommander = true
	now, off := mutateAnswers(t, mutateView(elves, trostani))
	if now != "under" {
		t.Errorf("the heuristic chose %q for Llanowar Elves onto Trostani, want under", now)
	}
	if off != "over" {
		t.Errorf("with PriceMutateOverUnder off the heuristic chose %q; the test no longer shows the difference", off)
	}
}

// Seed 11600301's turn 4: Quartzwood Crasher (6/6) onto Sunfrill
// Imitator (3/3) still goes over.
func TestMutateBigCardGoesOver(t *testing.T) {
	crasher := creature(cardID(1), 0, "Quartzwood Crasher", 6, 6)
	imitator := creature(cardID(2), 0, "Sunfrill Imitator", 3, 3)
	if now, _ := mutateAnswers(t, mutateView(crasher, imitator)); now != "over" {
		t.Errorf("the heuristic chose %q for a 6/6 onto a 3/3, want over", now)
	}
}

// A legendary mutating card the bot already has a copy of goes under:
// over, the legend rule would take one of the two.
func TestMutateLegendGoesUnderBesideItsNamesake(t *testing.T) {
	top := creature(cardID(1), 0, "Nethroi, Apex of Death", 5, 5)
	top.TypeLine = "Legendary Creature — Cat Nightmare Beast"
	host := creature(cardID(2), 0, "Grizzly Bears", 2, 2)
	namesake := creature(cardID(3), 0, "Nethroi, Apex of Death", 5, 5)
	namesake.TypeLine = top.TypeLine
	if now, _ := mutateAnswers(t, mutateView(top, host, namesake)); now != "under" {
		t.Errorf("the heuristic chose %q with a second Nethroi out, want under", now)
	}
}
