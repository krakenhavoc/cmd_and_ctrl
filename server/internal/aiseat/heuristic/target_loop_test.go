package heuristic_test

import (
	"fmt"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// target_loop_test.go is Config.StopTargetLoops (target_loop.go): data42's
// cube deal 1042215 B, turn 8. The bot's Stolen Identity copied an
// opponent's Venser, Fervent Forger, and every Venser token's enter
// trigger offered that same Venser again: two more tokens per pick, a
// new trigger from a new source each time, the same words. Both seatings
// ran out the 10-minute wall.

const venserPickReason = "target permanent an opponent controls"

// venserPick is the i-th Venser token's target prompt on the given turn:
// a new choice and a new source every time, the same words, and the same
// opposing Venser and Sulfurous Springs to pick from.
func venserPick(t *testing.T, p *heuristic.Policy, turn, i int) string {
	t.Helper()
	choice := fmt.Sprintf("00000000-0000-4000-8000-%012d", 1042215000+turn*10000+i)
	source := fmt.Sprintf("00000000-0000-4000-9000-%012d", 1042215000+turn*10000+i)
	token := creature(source, 0, "Venser, Fervent Forger", 3, 3)
	token.TypeLine = "Legendary Creature — Human Artificer"
	token.ManaCost = "{2}{R}{R}"
	venser := creature(cardID(70), 1, "Venser, Fervent Forger", 3, 3)
	venser.TypeLine = "Legendary Creature — Human Artificer"
	venser.ManaCost = "{2}{R}{R}"
	springs := land(cardID(71), 1, func(c *protocol.CardView) {
		c.Name = "Sulfurous Springs"
		c.TypeLine = "Land"
	})
	view := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withTurn(turn, 0, "combat_damage"), withBattlefield(token, venser, springs),
		withChoice(protocol.PendingChoiceView{
			ID: choice, Kind: "pick_target", Chooser: seatID(0).String(),
			Source: source, Reason: venserPickReason,
			PickTarget: &protocol.LegalTargetsView{Min: 1, Max: 1, Cards: []string{venser.InstanceID, springs.InstanceID}},
		}))
	in := input(0, view,
		choiceMove(t, 0, choice, venser.Name, map[string]any{"target": map[string]any{"kind": "card", "id": venser.InstanceID}}),
		choiceMove(t, 0, choice, springs.Name, map[string]any{"target": map[string]any{"kind": "card", "id": springs.InstanceID}}),
	)
	return chose(t, in, decide(t, p, in))
}

func TestAVenserTokenStopsCopyingTheSameVenser(t *testing.T) {
	p := heuristic.New()
	for i := 0; i < 25; i++ {
		if got := venserPick(t, p, 8, i); got != "Venser, Fervent Forger" {
			t.Fatalf("pick %d of the turn: %q, want Venser (an ordinary pick takes the best target)", i+1, got)
		}
	}
	if got := venserPick(t, p, 8, 25); got != "Sulfurous Springs" {
		t.Fatalf("pick 26 of the turn: %q, want Sulfurous Springs (the loop is stopped)", got)
	}
	// A new turn starts the count again.
	if got := venserPick(t, p, 9, 0); got != "Venser, Fervent Forger" {
		t.Errorf("first pick of the next turn: %q, want Venser", got)
	}
}

func TestAVenserTokenLoopsWithTheSwitchOff(t *testing.T) {
	p := withConfig(func(c *heuristic.Config) { c.StopTargetLoops = false })
	for i := 0; i < 30; i++ {
		if got := venserPick(t, p, 8, i); got != "Venser, Fervent Forger" {
			t.Fatalf("pick %d with StopTargetLoops off: %q, want Venser", i+1, got)
		}
	}
}
