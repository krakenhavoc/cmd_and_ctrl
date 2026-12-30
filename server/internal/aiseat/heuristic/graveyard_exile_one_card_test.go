package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #9678 (bot276): graveyard_exile_one_card.go.

// relicTap is seat 0's Relic of Progenitus with its {T} row at index 0.
func relicTap(id string) protocol.CardView {
	c := protocol.CardView{InstanceID: id, Name: "Relic of Progenitus", TypeLine: "Artifact", ManaCost: "{1}",
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true}
	a := []string{"graveyard"}
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: "{T}: Target player exiles a card from their graveyard.", TapCost: true,
		Purpose: &protocol.PurposeView{Answers: &a},
	}}
	return c
}

func relicAt(t *testing.T, relic string, seat int) legal.Move {
	return activate(t, 0, relic, "Relic of Progenitus: target player exiles a card, at seat "+string(rune('0'+seat)), map[string]any{
		"targets": []map[string]string{{"kind": "player", "id": seatID(seat).String()}},
	})
}

func withoutPriceOneCardGraveyardExile() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceOneCardGraveyardExile = false
	return heuristic.NewWithConfig(cfg)
}

// Seed 2760002, turns 1 to 4: the tap was made at empty graveyards at
// +2.30. Every graveyard empty: pass.
func TestRelicTapWaitsForACard(t *testing.T) {
	relic := relicTap(cardID(1))
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append(manaLands(1, 0, 100), relic)...), withTurn(2, 0, "upkeep"))
	moves := []legal.Move{passMove(0)}
	for s := 0; s <= 3; s++ {
		moves = append(moves, relicAt(t, relic.InstanceID, s))
	}
	in := input(0, v, moves...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != passMove(0).Label {
		t.Errorf("chose %q, want pass: every graveyard is empty", got)
	}
	if got := chose(t, in, decide(t, withoutPriceOneCardGraveyardExile(), in)); got == passMove(0).Label {
		t.Errorf("switch off passed; the test no longer shows the old tap")
	}
}

// Seed 2760002, turn 3: one opposing graveyard holds a card, the others
// none. The tap goes there, not at the bot's own card. (In the main phase:
// at instant speed 0.3 is under InstantThreshold, so it waits.)
func TestRelicTapPicksTheGraveyardWithACard(t *testing.T) {
	relic := relicTap(cardID(1))
	own := withGraveyard(spell(cardID(10), 0, "Cultivate", "{2}{G}"))
	theirs := withGraveyard(spell(cardID(20), 2, "Night's Whisper", "{1}{B}"))
	v := newView([]protocol.PlayerView{newSeat(0, own), newSeat(1), newSeat(2, theirs), newSeat(3)},
		withBattlefield(append(manaLands(1, 0, 100), relic)...), withTurn(3, 0, "precombat_main"))
	want := relicAt(t, relic.InstanceID, 2)
	in := input(0, v, passMove(0), relicAt(t, relic.InstanceID, 0), relicAt(t, relic.InstanceID, 1), want, relicAt(t, relic.InstanceID, 3))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != want.Label {
		t.Errorf("chose %q, want the tap at the graveyard holding a card", got)
	}
}
