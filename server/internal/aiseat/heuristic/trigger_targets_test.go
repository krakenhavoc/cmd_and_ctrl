package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// trigger_targets_test.go pins Config.PriceTriggerTargets (#6679): the
// target of the bot's own trigger is priced by what its row declares it
// does to the pick. Niv-Mizzet's 1 damage at a creature it does not kill
// is not removal.

func nivMizzet(id string) protocol.CardView {
	c := creature(id, 0, "Niv-Mizzet, Parun", 5, 5)
	targets := []protocol.TargetPurposeView{{Slot: 0, Damage: 1}}
	c.AbilityRows = []protocol.AbilityRowView{
		{Kind: "triggered", Label: "Niv-Mizzet, Parun — deal 1 damage to any target", Purpose: &protocol.PurposeView{Targets: &targets}},
		{Kind: "triggered", Label: "Niv-Mizzet, Parun — draw a card", Purpose: &protocol.PurposeView{Draws: 1}},
	}
	return c
}

// pingInput is Niv-Mizzet's target prompt over the creatures and players
// given, one move per pick, labelled by the pick's name.
func pingInput(t *testing.T, src protocol.CardView, oppLife int, board []protocol.CardView, players ...int) aiseat.Input {
	t.Helper()
	const choiceID = "choice-ping"
	bf := append([]protocol.CardView{src}, board...)
	var cards []string
	var moves []legal.Move
	for _, c := range board {
		cards = append(cards, c.InstanceID)
		moves = append(moves, choiceMove(t, 0, choiceID, c.Name, map[string]any{"target": map[string]any{"kind": "card", "id": c.InstanceID}}))
	}
	var ps []string
	for _, i := range players {
		ps = append(ps, seatID(i).String())
		moves = append(moves, choiceMove(t, 0, choiceID, "Seat"+string(rune('0'+i)), map[string]any{"target": map[string]any{"kind": "player", "id": seatID(i).String()}}))
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(oppLife)), newSeat(2), newSeat(3)},
		withTurn(9, 0, "precombat_main"), withBattlefield(bf...),
		withChoice(protocol.PendingChoiceView{ID: choiceID, Kind: "pick_target", Chooser: seatID(0).String(),
			Source: src.InstanceID, Reason: "any target",
			SharedTargetKey: "oracle|triggered|0|Niv-Mizzet, Parun — deal 1 damage to any target|step0",
			PickTarget:      &protocol.LegalTargetsView{Min: 1, Max: 1, Cards: cards, Players: ps}}))
	return input(0, v, moves...)
}

func pingChosen(t *testing.T, on bool, in aiseat.Input) string {
	t.Helper()
	c := heuristic.DefaultConfig()
	c.PriceTriggerTargets = on
	return chose(t, in, decide(t, heuristic.NewWithConfig(c), in))
}

func TestTriggerPingKillsTheOneToughnessCreature(t *testing.T) {
	titan := creature(cardID(70), 3, "Sun Titan", 6, 6)
	snake := creature(cardID(71), 3, "Snake", 1, 1)
	snake.IsToken = true
	snake.Abilities = []string{"Deathtouch"}
	in := pingInput(t, nivMizzet(cardID(60)), 40, []protocol.CardView{titan, snake})
	if got := pingChosen(t, true, in); got != "Snake" {
		t.Errorf("pinged %q, want the 1/1 it kills", got)
	}
	if got := pingChosen(t, false, in); got != "Sun Titan" {
		t.Errorf("PriceTriggerTargets off pinged %q, want the old pick (the 6/6 priced as removed)", got)
	}
}

func TestTriggerPingGoesFaceOverACreatureItCannotKill(t *testing.T) {
	master := creature(cardID(72), 1, "Master of Etherium", 7, 7)
	in := pingInput(t, nivMizzet(cardID(60)), 10, []protocol.CardView{master}, 1)
	if got := pingChosen(t, true, in); got != "Seat1" {
		t.Errorf("pinged %q, want the opponent at 10, not a 7/7 that survives", got)
	}
}

func TestTriggerTargetWithoutADeclaredEntryKeepsTheOldPrice(t *testing.T) {
	src := creature(cardID(60), 0, "Pinger", 1, 1)
	src.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Pinger — deal 1 damage to any target"}}
	titan := creature(cardID(70), 3, "Sun Titan", 6, 6)
	snake := creature(cardID(71), 3, "Snake", 1, 1)
	in := pingInput(t, src, 40, []protocol.CardView{titan, snake})
	if on, off := pingChosen(t, true, in), pingChosen(t, false, in); on != off {
		t.Errorf("an undeclared row picked %q with the switch on and %q off, want no change", on, off)
	}
}
