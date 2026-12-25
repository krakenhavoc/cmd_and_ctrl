package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// enters_land_tokens_internal_test.go: the two-turn comparison prices
// next turn's Avenger of Zendikar with the lands this turn's ramp puts
// out (#8079, plannedLandTokens), so two searched lands make it bigger
// than one.
func TestNextTurnsAvengerCountsThisTurnsRampLands(t *testing.T) {
	me := seatA.String()
	v := protocol.GameView{Turn: protocol.TurnView{Seq: 6, Number: 6, Step: "precombat_main"}}
	for i, id := range []string{me, seatB.String()} {
		v.Seats = append(v.Seats, protocol.PlayerView{ID: id, Seat: i, Life: 40})
	}
	for i := 0; i < 6; i++ {
		v.Battlefield.Cards = append(v.Battlefield.Cards, protocol.CardView{InstanceID: string(rune('a' + i)), Name: "Forest",
			TypeLine: "Basic Land — Forest", Controller: me, Owner: me})
	}
	avenger := &protocol.CardView{InstanceID: "avenger", Name: "Avenger of Zendikar", TypeLine: "Creature — Elemental",
		ManaCost: "{5}{G}{G}", Power: 5, Toughness: 5, Controller: me, Owner: me,
		Purpose: &protocol.PurposeView{TokensCounted: tokensByLands, CreatureTokenToughness: 1}}
	ramp := func(lands int) []*planCandidate {
		c := &protocol.CardView{InstanceID: "ramp", Name: "Ramp", TypeLine: "Sorcery", ManaCost: "{2}{G}",
			Purpose: &protocol.PurposeView{Lands: lands}}
		return []*planCandidate{{card: c}}
	}
	price := func(cfg Config, lands int) float64 {
		p := NewWithConfig(cfg)
		st := p.newState(aiseat.Input{View: v, Seat: seatA})
		return p.plannedLandTokens(st, avenger, ramp(lands))
	}
	cfg := DefaultConfig()
	one, two := price(cfg, 1), price(cfg, 2)
	if !(one > 0) || !(two > one) {
		t.Errorf("one land %.2f, two %.2f: want each searched land worth a Plant", one, two)
	}
	if got := price(cfg, 0); got != 0 {
		t.Errorf("no land: %.2f, want 0", got)
	}
	off := cfg
	off.PriceEntersLandTokens = false
	if got := price(off, 2); got != 0 {
		t.Errorf("switch off: %.2f, want 0", got)
	}
}
