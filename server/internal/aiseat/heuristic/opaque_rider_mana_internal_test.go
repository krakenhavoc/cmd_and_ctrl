package heuristic

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #8121, seed 10010503 (m3c-creative-energy, own turn 4): Island,
// Mountain and Hourglass of the Lost untapped. The plan counted the
// Hourglass's "{T}: Add {W}. Put a time counter on this artifact." as a
// third mana for Aethersphere Harvester {3}, which the engine never
// offered: the auto-tapper skips that row. Marked auto_tap_skips, it is
// no mana to the bot, on the battlefield and on a rock in hand.
func TestARowTheAutoTapperSkipsIsNoMana(t *testing.T) {
	me := uuid.New()
	hourglassRow := protocol.ManaAbilityView{TapCost: true, Produced: "{W}",
		Label: "{T}: Add {W}. Put a time counter on this artifact.", AutoTapSkips: true}
	hourglass := protocol.CardView{Name: "Hourglass of the Lost", TypeLine: "Artifact",
		ManaAbilities: []protocol.ManaAbilityView{hourglassRow}}
	v := planSeatView(me, []protocol.CardView{planLand("{U}"), planLand("{R}"), hourglass})
	inHand := hourglass
	inHand.InstanceID, inHand.ManaCost = uuid.NewString(), "{2}{W}"
	v.Seats[0].Hand.Cards = []protocol.CardView{inHand}

	for _, c := range []struct {
		on   bool
		want int
	}{{true, 2}, {false, 3}} {
		cfg := DefaultConfig()
		cfg.DropOpaqueRiderMana = c.on
		p := NewWithConfig(cfg)
		st := p.newState(aiseat.Input{Seat: me, View: v})
		if got := len(st.manaAvailable(p.manaModel(st))); got != c.want {
			t.Errorf("DropOpaqueRiderMana %v: %d mana available, want %d", c.on, got, c.want)
		}
		hand := st.seatHand()
		if got := len(castAddsMana(&hand[0], purposeSet{}, p.manaModel(st))); got != c.want-2 {
			t.Errorf("DropOpaqueRiderMana %v: a second Hourglass in hand adds %d sources, want %d", c.on, got, c.want-2)
		}
	}
	// The shared view is never written.
	if !v.Battlefield.Cards[2].ManaAbilities[0].AutoTapSkips || len(v.Seats[0].Hand.Cards[0].ManaAbilities) != 1 {
		t.Error("the view was written")
	}
}
