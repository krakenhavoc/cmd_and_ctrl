package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// trigger_sweep_test.go is #7803 (judged56, seed 7960305 round 9):
// Bane of Progress's enters trigger, "destroy all artifacts and
// enchantments", is on the stack. Its sweep is declared on the card,
// and its one triggered row declares nothing, so before
// Config.StackTriggerSweeps the bot read nothing on the stack as doomed.

// baneTable is the window: the controller's Bane of Progress on the
// battlefield with its trigger on the stack, the bot's Viscera Seer and
// an artifact creature the trigger destroys.
func baneTable(baneController int) protocol.GameView {
	seer := viscera(cardID(1), 0)
	thopter := creature(cardID(3), 0, "Ornithopter", 0, 2)
	thopter.TypeLine = "Artifact Creature — Thopter"
	bane := creature(cardID(9), baneController, "Bane of Progress", 2, 2)
	bane.TypeLine = "Creature — Elemental"
	bane.Purpose = &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "artifacts_and_enchantments", How: "destroy"}}
	bane.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Destroy all artifacts and enchantments"}}
	item := protocol.StackItemView{ID: "bane-etb", Kind: "triggered", Controller: seatID(baneController).String(),
		SourceCardID: cardID(9), Label: "Bane of Progress — destroy all artifacts and enchantments"}
	return newView(
		[]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(seer, thopter, bane),
		withStackItems(item),
		withTurn(8, baneController, "precombat_main"),
	)
}

// The artifact creature the trigger destroys goes to the outlet, whoever
// controls the Bane; with the switch off the bot keeps it, and it dies.
func TestATriggeredSweepDoomsWhatItTakes(t *testing.T) {
	for _, bane := range []int{0, 1} {
		for _, on := range []bool{true, false} {
			cfg := heuristic.DefaultConfig()
			cfg.StackTriggerSweeps = on
			p := heuristic.NewWithConfig(cfg)
			in := input(0, baneTable(bane), passMove(0), sacMove(t, 0, cardID(1), "Sacrifice Ornithopter", cardID(3)))
			want := "Pass priority"
			if on {
				want = "Sacrifice Ornithopter"
			}
			if got := chose(t, in, decide(t, p, in)); got != want {
				t.Errorf("Bane under seat %d, switch %v: chose %q, want %q", bane, on, got, want)
			}
		}
	}
}

// A creature the trigger doesn't take is not doomed by it.
func TestATriggeredSweepLeavesWhatItDoesNotTake(t *testing.T) {
	v := baneTable(1)
	v.Battlefield.Cards[1].TypeLine = "Creature — Bird"
	in := input(0, v, passMove(0), sacMove(t, 0, cardID(1), "Sacrifice Ornithopter", cardID(3)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("chose %q, want Pass priority", got)
	}
}

// A source with a second triggered row could be using either, so its
// card-level sweep is not read for the item.
func TestACardSweepIsNotReadForASecondTriggeredRow(t *testing.T) {
	v := baneTable(1)
	bane := &v.Battlefield.Cards[2]
	bane.AbilityRows = append(bane.AbilityRows, protocol.AbilityRowView{Kind: "triggered", Label: "Draw a card"})
	in := input(0, v, passMove(0), sacMove(t, 0, cardID(1), "Sacrifice Ornithopter", cardID(3)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("chose %q, want Pass priority", got)
	}
}

// A triggered row that declares its own sweep (a saga chapter) is read
// whatever else its source declares.
func TestATriggeredRowsOwnSweepIsRead(t *testing.T) {
	v := baneTable(1)
	bane := &v.Battlefield.Cards[2]
	bane.Purpose = nil
	bane.AbilityRows = []protocol.AbilityRowView{
		{Kind: "triggered", Label: "Draw a card"},
		{Kind: "triggered", Label: "Destroy all artifacts and enchantments",
			Purpose: &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "artifacts_and_enchantments", How: "destroy"}}},
	}
	in := input(0, v, passMove(0), sacMove(t, 0, cardID(1), "Sacrifice Ornithopter", cardID(3)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Sacrifice Ornithopter" {
		t.Errorf("chose %q, want Sacrifice Ornithopter", got)
	}
}
