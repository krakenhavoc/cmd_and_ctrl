package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// mill_plan_test.go pins Config.MillNeedsPlan (#7613): mana is not spent
// milling an opponent unless the bot has a use for it.

const drownyardRow = "{1}{U}{B}, {T}: Target player mills three cards."

func millLand(id, name, label, cost string, n int) protocol.CardView {
	c := emptyWhenRow(land(id, 0), label, cost, protocol.PurposeView{TargetMills: n})
	c.Name = name
	c.ActivatedAbilities[0].TapCost = true
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: label, Purpose: c.ActivatedAbilities[0].Purpose}}
	return c
}

// judged-ed701d2a-1511-s1, judged-f7132d57-1226-s2, judged-14c6820c-1537-s3:
// Nephalia Drownyard milled three cards of an 80-card library.
func TestAMillWithoutAPlanIsNotPaidFor(t *testing.T) {
	drownyard := millLand(cardID(1), "Nephalia Drownyard", drownyardRow, "{1}{U}{B}", 3)
	free := millLand(cardID(1), "Codex Shredder", "{T}: Target player mills a card.", "", 1)
	second := millLand(cardID(2), "Zellix, Sanity Flayer", "{1}, {T}: Target player mills three cards.", "{1}", 3)
	crab := creature(cardID(3), 0, "Hedron Crab", 0, 2)
	crab.Purpose = &protocol.PurposeView{MillPlan: true}
	theirs := crab
	theirs.Controller, theirs.Owner = seatID(1).String(), seatID(1).String()
	for _, tc := range []struct {
		name    string
		source  protocol.CardView
		library int
		hand    []protocol.CardView
		board   []protocol.CardView
		refused bool
	}{
		{"three of eighty", drownyard, 80, nil, nil, true},
		{"an opponent's mill card is no plan of ours", drownyard, 80, nil, []protocol.CardView{theirs}, true},
		{"a mill card in play", drownyard, 80, nil, []protocol.CardView{crab}, false},
		{"a mill card in hand", drownyard, 80, []protocol.CardView{crab}, nil, false},
		{"a second mill row", drownyard, 80, []protocol.CardView{second}, nil, false},
		{"a library this empties soon", drownyard, 30, nil, nil, false},
		{"the last cards", drownyard, 3, nil, nil, false},
		{"a free tap", free, 80, nil, nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			board := append([]protocol.CardView{tc.source, land(cardID(10), 0), land(cardID(11), 0), land(cardID(12), 0)}, tc.board...)
			v := newView([]protocol.PlayerView{newSeat(0, withHand(tc.hand...)), newSeat(1, withLibraryCount(tc.library))},
				withBattlefield(board...), withTurn(9, 0, "precombat_main"))
			move := activate(t, 0, cardID(1), tc.source.Name+": "+tc.source.ActivatedAbilities[0].Label,
				map[string]any{"targets": []map[string]string{playerTarget(1)}})
			in := input(0, v, passMove(0), move)
			want := move.Label
			if tc.refused {
				want = passMove(0).Label
			}
			if got := chose(t, in, decide(t, heuristic.New(), in)); got != want {
				t.Errorf("chose %q, want %q", got, want)
			}
			off := withConfig(func(c *heuristic.Config) { c.MillNeedsPlan = false })
			if got := chose(t, in, decide(t, off, in)); got != move.Label {
				t.Errorf("MillNeedsPlan off chose %q, want the mill", got)
			}
		})
	}
}
