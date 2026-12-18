package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// symmetric_damage_test.go covers Config.PriceSymmetricDamage (#6793):
// Descent into Avernus is cast only when the bot outlasts every live
// opponent under its growing upkeep damage.

func descentCard() protocol.CardView {
	return protocol.CardView{
		InstanceID: cardID(30), Name: "Descent into Avernus", TypeLine: "Enchantment", ManaCost: "{2}{R}",
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true,
		Purpose: &protocol.PurposeView{UpkeepDamageEachPlayerGrows: 2},
	}
}

// En-9043 s1 seq 1053 (27 against 32, 30 and 38) and E 5012 seq 2151
// (14 heads-up against 27), both judged wrong blind; the bot at the
// highest life still casts it.
func TestDescentIsCastOnlyWhenTheBotOutlastsTheTable(t *testing.T) {
	const label = "Cast Descent into Avernus"
	for _, tc := range []struct {
		name string
		me   int
		opps []int
		want bool
	}{
		{"27 against 32, 30 and 38", 27, []int{32, 30, 38}, false},
		{"14 heads-up against 27", 14, []int{27}, false},
		{"equal at 30", 30, []int{30}, false},
		{"40 against 20, 13 and 12", 40, []int{20, 13, 12}, true},
	} {
		seats := []protocol.PlayerView{newSeat(0, withLife(tc.me), withHand(descentCard()))}
		for i, l := range tc.opps {
			seats = append(seats, newSeat(i+1, withLife(l)))
		}
		v := newView(seats, withTurn(6, 0, "precombat_main"), withBattlefield(lands(3)...))
		in := input(0, v, passMove(0), castMove(t, 0, cardID(30), label))
		got := chose(t, in, decide(t, heuristic.New(), in))
		if (got == label) != tc.want {
			t.Errorf("%s: chose %q, want cast=%v", tc.name, got, tc.want)
		}
		if tc.name == "27 against 32, 30 and 38" {
			free := heuristic.DefaultConfig()
			free.PriceSymmetricDamage = false
			if got := chose(t, in, decide(t, heuristic.NewWithConfig(free), in)); got != label {
				t.Errorf("freedamage chose %q; the old price cast it", got)
			}
		}
	}
}
