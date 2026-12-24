package protocol

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #6611: a row that triggers when its own object dies says so on the wire.
func TestAbilityRowDiesOnTheWire(t *testing.T) {
	rows := viewOfAbilityRowList([]game.AbilityRow{
		{Kind: game.AbilityRowTriggered, Label: "Create a 1/1 Spirit", Dies: true},
		{Kind: game.AbilityRowTriggered, Label: "Search for a Plains"},
	})
	if len(rows) != 2 || !rows[0].Dies || rows[1].Dies {
		t.Fatalf("rows = %+v; want dies on the first only", rows)
	}
}

// #7099: a row that pays when its own object is dealt damage says so on
// the wire.
func TestAbilityRowDamagedPayoffOnTheWire(t *testing.T) {
	rows := viewOfAbilityRowList([]game.AbilityRow{
		{Kind: game.AbilityRowTriggered, Label: "It deals that much damage to any target", DamagedPayoff: true},
		{Kind: game.AbilityRowTriggered, Label: "It deals that much damage to you"},
	})
	if len(rows) != 2 || !rows[0].DamagedPayoff || rows[1].DamagedPayoff {
		t.Fatalf("rows = %+v; want damaged_payoff on the first only", rows)
	}
}

// #7637: a row that triggers only as its own object enters says so on the
// wire.
func TestAbilityRowEntersOnTheWire(t *testing.T) {
	rows := viewOfAbilityRowList([]game.AbilityRow{
		{Kind: game.AbilityRowTriggered, Label: "Drain for your devotion to black", Enters: true},
		{Kind: game.AbilityRowTriggered, Label: "Draw a card"},
	})
	if len(rows) != 2 || !rows[0].Enters || rows[1].Enters {
		t.Fatalf("rows = %+v; want enters on the first only", rows)
	}
}

// #7669: an Equipment's row that waits for its host's combat says which
// event on the wire.
func TestAbilityRowHostTriggerOnTheWire(t *testing.T) {
	rows := viewOfAbilityRowList([]game.AbilityRow{
		{Kind: game.AbilityRowTriggered, Label: "Search your library for a basic land", HostTrigger: game.HostAttacks},
		{Kind: game.AbilityRowTriggered, Label: "Draw a card"},
	})
	if len(rows) != 2 || rows[0].HostTrigger != "attacks" || rows[1].HostTrigger != "" {
		t.Fatalf("rows = %+v; want host_trigger on the first only", rows)
	}
}

// #7871: a row that is sure to make untapped Treasures as its own object
// enters, and one that makes artifacts enter tapped, say so on the wire.
func TestAbilityRowTreasuresOnTheWire(t *testing.T) {
	rows := viewOfAbilityRowList([]game.AbilityRow{
		{Kind: game.AbilityRowTriggered, Label: "Create two Treasures", Enters: true, EntersTreasures: 2},
		{Kind: game.AbilityRowStatic, Label: "Enter tapped", TapsArtifacts: game.ArtifactTapOpponents},
	})
	if len(rows) != 2 || rows[0].EntersTreasures != 2 || rows[0].TapsArtifacts != "" ||
		rows[1].EntersTreasures != 0 || rows[1].TapsArtifacts != "opponents" {
		t.Fatalf("rows = %+v; want enters_treasures 2, then taps_artifacts opponents", rows)
	}
}
