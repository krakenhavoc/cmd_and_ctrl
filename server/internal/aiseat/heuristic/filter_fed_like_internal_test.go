package heuristic

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestFilterIsFedAColourItMakes is #10309: Izzet Signet's {1} in the
// plan's mana model is paid with a Mountain, which the Signet gives
// back, not the only Plains (judged-b2b62ad6-728-s2).
func TestFilterIsFedAColourItMakes(t *testing.T) {
	signet := func() protocol.CardView {
		return protocol.CardView{Name: "Izzet Signet", TypeLine: "Artifact",
			ManaAbilities: []protocol.ManaAbilityView{{TapCost: true, ManaCost: "{1}", Produced: "{U}{R}"}}}
	}
	cases := []struct {
		name      string
		bf        []protocol.CardView
		like      bool
		want      []manaUnit
		payStroke bool // {2}{W}, Stroke of Midnight
	}{
		{"on: a Mountain feeds the Signet", []protocol.CardView{planLand("{W}"), planLand("{R}"), planLand("{R}"), signet()}, true,
			[]manaUnit{manaW, manaR, manaU, manaR}, true},
		{"off: the first land feeds it", []protocol.CardView{planLand("{W}"), planLand("{R}"), planLand("{R}"), signet()}, false,
			[]manaUnit{manaR, manaR, manaU, manaR}, false},
		{"on: no land of its colours, the first still feeds it", []protocol.CardView{planLand("{W}"), planLand("{B}"), signet()}, true,
			[]manaUnit{manaB, manaU, manaR}, false},
	}
	stroke := parseManaCost("{2}{W}", 0)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			me := uuid.New()
			p := New()
			st := p.newState(aiseat.Input{Seat: me, View: planSeatView(me, c.bf)})
			units := st.manaAvailable(manaModel{filterLike: c.like})
			got, want := sortedUnits(units), sortedUnits(c.want)
			if len(got) != len(want) {
				t.Fatalf("units = %v, want %v", got, want)
			}
			for i := range got {
				if got[i] != want[i] {
					t.Fatalf("units = %v, want %v", got, want)
				}
			}
			if ok := canPay(units, stroke); ok != c.payStroke {
				t.Fatalf("canPay({2}{W}) = %v, want %v", ok, c.payStroke)
			}
		})
	}
	if p := New(); !p.manaModel(p.newState(aiseat.Input{Seat: uuid.New(), View: planSeatView(uuid.New(), nil)})).filterLike {
		t.Fatal("PlanFilterFedLikeForLike is off by default")
	}
}
