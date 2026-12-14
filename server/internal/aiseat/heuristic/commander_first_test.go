package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #3615: the commander's first cast is worth more than a recast. In the
// curated-deck baseline the commander went uncast in a fifth of
// seat-games, outbid every main phase by a card of the same cost with a
// bigger body. A recast pays tax and keeps the old price.
func TestCommanderFirstCastOutbidsABiggerBody(t *testing.T) {
	for _, tc := range []struct {
		name  string
		casts int
		lands int
		on    string
		off   string
	}{
		{"first cast", 0, 3, "Cast Commander", "Cast Big Body"},
		{"recast", 1, 5, "Cast Big Body", "Cast Big Body"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cmdr := creature(cardID(999), 0, "Commander", 3, 3, commander())
			cmdr.ManaCost = "{2}{G}"
			big := creature(cardID(5), 0, "Big Body", 4, 4)
			big.ManaCost = "{2}{G}"
			seat := newSeat(0, withHand(big), withCommanderCasts(tc.casts))
			seat.Command = protocol.ZoneView{Kind: "command", Count: 1, Cards: []protocol.CardView{cmdr}}
			var bf []protocol.CardView
			for i := range tc.lands {
				bf = append(bf, planForest(cardID(30+i)))
			}
			v := newView([]protocol.PlayerView{seat, newSeat(1)}, withBattlefield(bf...))
			in := input(0, v,
				passMove(0),
				castMove(t, 0, big.InstanceID, "Cast Big Body"),
				commandCastMove(t, 0, cmdr.InstanceID, "Cast Commander"),
			)
			if got := chose(t, in, decide(t, heuristic.New(), in)); got != tc.on {
				t.Errorf("chose %q, want %q", got, tc.on)
			}
			cfg := heuristic.DefaultConfig()
			cfg.CommanderFirstCastBonus = 0
			if got := chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in)); got != tc.off {
				t.Errorf("knob off: chose %q, want %q", got, tc.off)
			}
		})
	}
	if heuristic.BaselineConfig().CommanderFirstCastBonus != 0 {
		t.Fatal("baseline must price a first cast like a recast")
	}
}
