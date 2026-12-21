package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// animate_attack_test.go is #6665's Config.PriceAnimateAttacks: Llanowar
// Loamspeaker's "Target land you control becomes a 3/3 Elemental
// creature with haste until end of turn" priced by the attack the land
// makes.

const loamspeakerRow = "{T}: Target land you control becomes a 3/3 Elemental creature with haste until end of turn. It's still a land. Activate only as a sorcery."

func loamspeaker(id string) protocol.CardView {
	c := creature(id, 0, "Llanowar Loamspeaker", 1, 3)
	c.TypeLine = "Creature — Elf Druid"
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: loamspeakerRow, TapCost: true,
		Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{
			Slot: 0, UntilEndOfTurn: "benefit", Animates: true,
			Pump: &protocol.PumpView{Power: 3, Toughness: 3, Keywords: []string{"haste"}},
		}}},
	}}
	return c
}

// loamspeakerWindow is the bot's precombat main on turn 9 with
// Loamspeaker and seven untapped Forests, an opponent at `life` with
// `blockers`, and the moves: pass, or the row on the first Forest.
func loamspeakerWindow(t *testing.T, life int, tapped bool, blockers ...protocol.CardView) aiseat.Input {
	t.Helper()
	ls := loamspeaker(cardID(1))
	bf := []protocol.CardView{ls}
	for i := range 7 {
		bf = append(bf, manaLand(cardID(20+i), 0, "Forest", "Basic Land — Forest", "{G}"))
	}
	bf[1].Tapped = tapped
	bf = append(bf, blockers...)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(life))},
		withBattlefield(bf...),
		withTurn(9, 0, "precombat_main"))
	act := legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: "Llanowar Loamspeaker: " + loamspeakerRow, Source: uuid.MustParse(ls.InstanceID),
		Params: mustJSON(t, map[string]any{"source_card_id": ls.InstanceID, "ability_index": 0,
			"targets": []map[string]any{{"kind": "card", "id": cardID(20)}}}),
	}
	return input(0, v, passMove(0), act)
}

func noAnimateAttacks() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceAnimateAttacks = false
	return heuristic.NewWithConfig(c)
}

// An opponent at 20 with no creature: the land swings for 3.
func TestLoamspeakerAnimatesALandIntoAnOpenBoard(t *testing.T) {
	in := loamspeakerWindow(t, 20, false)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != in.Moves[1].Label {
		t.Errorf("the heuristic chose %q, want the Forest animated to attack", got)
	}
	if got := chose(t, in, decide(t, noAnimateAttacks(), in)); got == in.Moves[1].Label {
		t.Errorf("with PriceAnimateAttacks off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// Behind a 5/5 the 3/3 land would die in a block: no attack, no row.
func TestLoamspeakerKeepsTheLandHomeFromABlocker(t *testing.T) {
	in := loamspeakerWindow(t, 20, false, creature(cardID(30), 1, "Wall Troll", 5, 5))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == in.Moves[1].Label {
		t.Errorf("the heuristic chose %q into a 5/5, want the land kept home", got)
	}
}

// A tapped land cannot attack once animated.
func TestLoamspeakerLeavesATappedLand(t *testing.T) {
	in := loamspeakerWindow(t, 20, true)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == in.Moves[1].Label {
		t.Errorf("the heuristic chose %q on a tapped Forest, want a pass", got)
	}
}
