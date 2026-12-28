package heuristic_test

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #9926 (judged126, seed 12600101 turn 3): at a four-player table the bot
// sacrificed Strip Mine to destroy an opponent's Temple of Malady, priced
// as a heads-up trade (+0.48 against pass). With LandTradeShare the swap
// of its land for one opponent's plain land passes; heads-up, and against
// a land that does more than make one mana, the trade keeps its price. A
// City of Brass's damage to its own controller and a fetch row don't make
// a land worth more than a land.
func TestStripMineAtAFourPlayerTableKeepsItsLand(t *testing.T) {
	strip := land(cardID(1), 0)
	strip.Name, strip.TypeLine = "Strip Mine", "Land"
	strip.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, TapCost: true, SacrificeSelf: true, Label: "{T}, Sacrifice this land: Destroy target land."}}
	strip.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: "{T}, Sacrifice this land: Destroy target land.", SacrificeSelf: true}}
	own := land(cardID(2), 0)
	temple := land(cardID(3), 1)
	temple.Name, temple.TypeLine = "Temple of Malady", "Land"
	temple.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Scry 1", Enters: true, Spent: true}}
	utility := land(cardID(4), 2)
	utility.Name, utility.TypeLine = "Kessig Wolf Run", "Land"
	utility.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: "{X}{R}{G}, {T}: Target creature gets +X/+0 and gains trample until end of turn."}}
	brass := land(cardID(5), 3)
	brass.Name, brass.TypeLine = "City of Brass", "Land"
	brass.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "1 damage to you"}}
	expanse := land(cardID(6), 1)
	expanse.Name, expanse.TypeLine = "Terramorphic Expanse", "Land"
	expanse.ManaAbilities = nil
	expanse.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", SacrificeSelf: true, Purpose: &protocol.PurposeView{Lands: 1},
		Label: "{T}, Sacrifice this land: Search your library for a basic land card, put it onto the battlefield tapped, then shuffle."}}
	move := func(target protocol.CardView) legal.Move {
		return activate(t, 0, strip.InstanceID, "Strip Mine targeting "+target.Name, map[string]any{
			"targets": []protocol.TargetRefView{{Kind: "card", ID: target.InstanceID}},
		})
	}
	four := []protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)}
	two := []protocol.PlayerView{newSeat(0), newSeat(1)}
	off := heuristic.DefaultConfig()
	off.LandTradeShare = false
	for _, tc := range []struct {
		name   string
		seats  []protocol.PlayerView
		target protocol.CardView
		cfg    heuristic.Config
		trade  bool
	}{
		{"four players, a Temple", four, temple, heuristic.DefaultConfig(), false},
		{"four players, a Temple, switch off", four, temple, off, true},
		{"heads-up, a Temple", two, temple, heuristic.DefaultConfig(), true},
		{"four players, a City of Brass", four, brass, heuristic.DefaultConfig(), false},
		{"four players, a Terramorphic Expanse", four, expanse, heuristic.DefaultConfig(), false},
		{"four players, a utility land", four, utility, heuristic.DefaultConfig(), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cards := []protocol.CardView{strip, own, tc.target}
			v := newView(tc.seats, withBattlefield(cards...), withTurn(3, 0, "precombat_main"))
			in := input(0, v, passMove(0), move(tc.target))
			d, err := heuristic.NewWithConfig(tc.cfg).Decide(context.Background(), in)
			if err != nil {
				t.Fatal(err)
			}
			if traded := in.Moves[d.Index].Kind != legal.KindPass; traded != tc.trade {
				t.Errorf("traded Strip Mine: %v, want %v (%s)", traded, tc.trade, d.Reason)
			}
		})
	}
}
