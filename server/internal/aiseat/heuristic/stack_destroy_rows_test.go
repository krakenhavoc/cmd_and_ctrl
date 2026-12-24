package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// stack_destroy_rows_test.go is #7831's Config.StackDestroyRows.

func noStackDestroyRows() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.StackDestroyRows = false
	return heuristic.NewWithConfig(c)
}

// destroyOnTheStack is seed 600062's T5 window (kind "triggered"): seat
// 1's Lamentation enters trigger destroys seat 2's 4/4 Dragon, and the
// bot holds Pongify. Kind "activated" is seed 600044's T7: seat 1's Ugin,
// the Ineffable's −3 at the Dragon. indestructible gives the Dragon
// indestructible.
func destroyOnTheStack(t *testing.T, kind string, indestructible bool) aiseat.Input {
	t.Helper()
	var opts []cardOpt
	if indestructible {
		opts = append(opts, keywords("indestructible"))
	}
	dragon := creature(cardID(1), 2, "Dragon", 4, 4, opts...)
	dragon.ManaCost = "{3}{R}{R}"
	var src protocol.CardView
	var item protocol.StackItemView
	switch kind {
	case "triggered":
		src = creature(cardID(2), 1, "Lamentation", 5, 4)
		src.Purpose = &protocol.PurposeView{EntersRemovesCreature: 1}
		src.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Enters: true, Label: "Destroy target creature an opponent controls. You gain 3 life"}}
		item = protocol.StackItemView{ID: "item-lament", Kind: "triggered", SourceCardID: src.InstanceID,
			Label: "Lamentation — destroy target creature an opponent controls. You gain 3 life"}
	case "activated", "activated-graveyard":
		label := "−3: Destroy target permanent that's one or more colors."
		src = protocol.CardView{InstanceID: cardID(2), Name: "Ugin, the Ineffable", Owner: seatID(1).String(), Controller: seatID(1).String(),
			TypeLine: "Legendary Planeswalker — Ugin", ManaCost: "{6}", KnownByYou: true, Counters: map[string]int{"loyalty": 1}}
		purpose := &protocol.PurposeView{DestroysTarget: true}
		src.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: label, Purpose: purpose}}
		loyalty := -3
		src.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 1, Label: label, LoyaltyCost: &loyalty, Purpose: purpose}}
		item = protocol.StackItemView{ID: "item-ugin", Kind: "activated", SourceCardID: src.InstanceID, Label: label}
	}
	item.Controller, item.Owner = seatID(1).String(), seatID(1).String()
	item.Targets = []protocol.TargetRefView{{Kind: "card", ID: dragon.InstanceID}}
	pongify := spell(cardID(20), 0, "Pongify", "{U}")
	pongify.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	onBoard := []protocol.CardView{dragon, src}
	var seat1 []seatOpt
	if kind == "activated-graveyard" {
		// Ugin's −3 took its last loyalty: it is in the graveyard, whose
		// view lists its rows but no activations (seed 600044, T10).
		src.ActivatedAbilities = nil
		src.Counters = nil
		onBoard = onBoard[:1]
		seat1 = append(seat1, withGraveyard(src))
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(pongify)), newSeat(1, seat1...), newSeat(2)},
		withBattlefield(append(onBoard, manaLands(1, 0, 100)...)...),
		withStackItems(item),
		withTurn(5, 1, "precombat_main"),
	)
	return input(0, v, passMove(0), castMove(t, 0, pongify.InstanceID, "Cast Pongify targeting Dragon", cardTarget(dragon.InstanceID)))
}

// The bot keeps Pongify when an opponent's Lamentation trigger or Ugin
// −3 already destroys the Dragon, Ugin on the battlefield or already in
// the graveyard.
func TestNoRemovalAtAPickADestroyOnTheStackTakes(t *testing.T) {
	for _, kind := range []string{"triggered", "activated", "activated-graveyard"} {
		t.Run(kind, func(t *testing.T) {
			in := destroyOnTheStack(t, kind, false)
			if got := chose(t, in, decide(t, noStackDestroyRows(), in)); got == "Pass priority" {
				t.Fatalf("with the switch off the heuristic passed; the test shows nothing")
			}
			d := decide(t, heuristic.New(), in)
			if got := chose(t, in, d); got != "Pass priority" {
				t.Errorf("chose %q (%q), want Pongify kept", got, d.Reason)
			}
		})
	}
	if heuristic.BaselineConfig().StackDestroyRows {
		t.Fatal("baseline must read the stack as before")
	}
}

// An indestructible Dragon survives the destroy, so it is still answered.
func TestRemovalStillAnswersAnIndestructiblePickOfADestroy(t *testing.T) {
	for _, kind := range []string{"triggered", "activated"} {
		t.Run(kind, func(t *testing.T) {
			in := destroyOnTheStack(t, kind, true)
			on := chose(t, in, decide(t, heuristic.New(), in))
			off := chose(t, in, decide(t, noStackDestroyRows(), in))
			if on != off {
				t.Errorf("chose %q, want %q as with the switch off", on, off)
			}
		})
	}
}
