package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// The life bars scale with the table's starting life under
// Config.ScaleLifeToStart (#7192), and stay as configured at 40, with
// no settings, or with the switch off.
func TestStartLifeScalesTheLifeBars(t *testing.T) {
	for _, tc := range []struct {
		start                           int
		off                             bool
		danger, chump, trade, phyrexian int
	}{
		{start: 40, danger: 10, chump: 8, trade: 20, phyrexian: 10},
		{start: 20, danger: 5, chump: 4, trade: 10, phyrexian: 5},
		{start: 30, danger: 8, chump: 6, trade: 15, phyrexian: 8},
		{start: 0, danger: 10, chump: 8, trade: 20, phyrexian: 10},
		{start: 20, off: true, danger: 10, chump: 8, trade: 20, phyrexian: 10},
	} {
		cfg := DefaultConfig()
		cfg.ScaleLifeToStart = !tc.off
		p := NewWithConfig(cfg)
		v := protocol.GameView{Seats: []protocol.PlayerView{{ID: "s0", Life: tc.start}}}
		if tc.start > 0 {
			v.Settings = &protocol.TableSettingsView{StartingLife: tc.start}
		}
		st := p.newState(aiseat.Input{View: v})
		got := [4]int{st.w.DangerLife, st.lifeBar(cfg.BlockChumpLife), st.lifeBar(cfg.BlockCardTradeLife), st.lifeBar(phyrexianLifeFloor)}
		if want := [4]int{tc.danger, tc.chump, tc.trade, tc.phyrexian}; got != want {
			t.Errorf("start %d off=%v: danger/chump/trade/phyrexian %v, want %v", tc.start, tc.off, got, want)
		}
	}
}
