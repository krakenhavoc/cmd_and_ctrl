package protocol

import (
	"encoding/json"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// A Background's grant reaches the wire whole, says nothing it does not
// have, and leaves the card's own price alone (#8402, ADR 0251).
func TestCommanderGrantOnTheWire(t *testing.T) {
	for want, g := range map[string]game.CommanderGrant{
		`{"commander_grant":{"does":{"fires":"your_upkeep","target_counters":2},"as_it_enters":true}}`: {AsItEnters: true, Does: &game.Purpose{Fires: game.FiresYourUpkeep, TargetCounters: 2}},
		`{"commander_grant":{"team":{"pump":{"power":2,"toughness":2},"tokens_only":true}}}`:           {Team: &game.StandingGrant{Pump: game.Pump{Power: 2, Toughness: 2}, TokensOnly: true}},
		`{"commander_grant":{"pump":{"keywords":["menace"]}}}`:                                         {Pump: game.Pump{Keywords: []string{"menace"}}},
	} {
		v := viewOfPurpose(game.Purpose{CommanderGrant: &g})
		raw, err := json.Marshal(v)
		if err != nil || string(raw) != want {
			t.Errorf("%s (%v), want %s", raw, err, want)
		}
		if v.Priced() {
			t.Errorf("%s is priced as the card's own effect", raw)
		}
	}
}
