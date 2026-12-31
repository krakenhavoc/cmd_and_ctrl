package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cmdr_track_reserve_internal_test.go is Config.OpenedTrackMeetsReserve
// (judged159) on judged-b22a1164-1590-s0: the bot on 10 life, Satya,
// Aetherflux Genius its only creature, Path to Exile in hand, Trostani the
// only creature able to block Satya, Wurmcoil Engine tapped.
const satyaReserveWindow = "judged-b22a1164-1590-s0"

const pathAtTrostani = "Cast Path to Exile targeting Trostani, Selesnya's Voice"

func satyaReserveState(t *testing.T, cfg Config, in aiseat.Input) (*Policy, *state, *SeatEval, *protocol.CardView, *protocol.CardView) {
	t.Helper()
	p := NewWithConfig(cfg)
	st := p.newState(in)
	satya := windowCard(t, in, "Satya, Aetherflux Genius")
	tro := windowCard(t, in, "Trostani, Selesnya's Voice")
	for _, o := range st.opps {
		if o.ID == tro.Controller {
			return p, st, o, satya, tro
		}
	}
	t.Fatal("no seat controls Trostani")
	return nil, nil, nil, nil, nil
}

func TestPathWaitsWhenTheReserveKeepsSatyaHome(t *testing.T) {
	in := loadStrengthPosition(t, satyaReserveWindow)
	if got := decidedLabel(t, DefaultConfig(), in); got == pathAtTrostani {
		t.Errorf("on: chose %q", got)
	}
	off := DefaultConfig()
	off.OpenedTrackMeetsReserve = false
	if got := decidedLabel(t, off, in); got != pathAtTrostani {
		t.Errorf("off: chose %q; the test no longer shows the switch", got)
	}
	if BaselineConfig().OpenedTrackMeetsReserve {
		t.Error("OpenedTrackMeetsReserve is on in BaselineConfig")
	}
}

// The reserve alone takes the hit away: above ReserveLife, or with a
// second body at home, or with vigilance, Satya's hit is opened again.
func TestTheReserveIsWhatClosesTheTrack(t *testing.T) {
	for _, tc := range []struct {
		name   string
		edit   func(in aiseat.Input)
		opened bool
	}{
		{"as it was", func(aiseat.Input) {}, false},
		{"at 40 life", func(in aiseat.Input) {
			for i := range in.View.Seats {
				if in.View.Seats[i].ID == in.Seat.String() {
					in.View.Seats[i].Life = 40
				}
			}
		}, true},
		{"Satya has vigilance", func(in aiseat.Input) {
			for i := range in.View.Battlefield.Cards {
				if c := &in.View.Battlefield.Cards[i]; c.Name == "Satya, Aetherflux Genius" {
					c.Abilities = append(append([]string(nil), c.Abilities...), "Vigilance")
				}
			}
		}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := loadStrengthPosition(t, satyaReserveWindow)
			in.View.Seats = append([]protocol.PlayerView(nil), in.View.Seats...)
			in.View.Battlefield.Cards = append([]protocol.CardView(nil), in.View.Battlefield.Cards...)
			tc.edit(in)
			p, st, o, _, tro := satyaReserveState(t, DefaultConfig(), in)
			gain := p.commanderTrackOpened(st, o, []*protocol.CardView{tro})
			if got := gain > 0; got != tc.opened {
				t.Errorf("opened %.2f, want opened=%v", gain, tc.opened)
			}
		})
	}
}
