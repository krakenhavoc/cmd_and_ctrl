package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// doomed_fuel_test.go is #8143's Config.FuelOrderSeesDoom: on a wide board
// the outlet's offered payments include the creature removal is taking.

// doomedFuelRank is how many of the other candidates the order prices strictly
// below id: the enumerator offers the MaxExpansionPerSource cheapest.
func doomedFuelRank(t *testing.T, cfg heuristic.Config, v protocol.GameView, id string, others []string) int {
	t.Helper()
	order := heuristic.NewWithConfig(cfg).CostFuelPrice(aiseat.Input{View: v, Seat: seatID(0)})
	mine := order(legal.TargetCandidate{ID: uuid.MustParse(id)})
	n := 0
	for _, o := range others {
		if order(legal.TargetCandidate{ID: uuid.MustParse(o)}) < mine {
			n++
		}
	}
	return n
}

// Seed 10610001, turn 10: Swords to Plowshares at Bloodroot Apothecary,
// beside Chittering Witch and a dozen Rats. The Apothecary must rank among
// the first twelve payments, or the Witch is never offered it.
func TestDoomedCreatureIsOfferedFirstOnAWideBoard(t *testing.T) {
	for _, tc := range []struct {
		name  string
		spell func() (protocol.CardView, protocol.StackItemView)
	}{
		{"exile", func() (protocol.CardView, protocol.StackItemView) {
			return exileSpell(1, cardID(90), "Swords to Plowshares", cardID(2))
		}},
		{"declared destroy", func() (protocol.CardView, protocol.StackItemView) {
			c, it := removal(1, cardID(90), cardID(2))
			c.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
			return c, it
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			witch := viscera(cardID(1), 0)
			doomed := creature(cardID(2), 0, "Bloodroot Apothecary", 3, 3)
			bf := []protocol.CardView{witch, doomed}
			var rats []string
			for i := 0; i < 13; i++ {
				r := creature(cardID(10+i), 0, "Rat", 1, 1)
				r.IsToken = true
				bf = append(bf, r)
				rats = append(rats, cardID(10+i))
			}
			spell, item := tc.spell()
			v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
				withBattlefield(bf...), withStack(spell), withStackItems(item),
				withTurn(10, 1, "end"))
			if got := doomedFuelRank(t, heuristic.DefaultConfig(), v, cardID(2), rats); got != 0 {
				t.Errorf("%d Rats rank below the doomed Apothecary, want 0", got)
			}
			off := heuristic.DefaultConfig()
			off.FuelOrderSeesDoom = false
			if got := doomedFuelRank(t, off, v, cardID(2), rats); got < 12 {
				t.Errorf("with FuelOrderSeesDoom off only %d Rats rank below the Apothecary; the test no longer shows #8143", got)
			}
		})
	}
}

// Nothing on the stack: the Apothecary keeps its whole price, so the Rats
// still go first.
func TestUndoomedCreatureKeepsItsFuelPrice(t *testing.T) {
	witch := viscera(cardID(1), 0)
	keep := creature(cardID(2), 0, "Bloodroot Apothecary", 3, 3)
	rat := creature(cardID(10), 0, "Rat", 1, 1)
	rat.IsToken = true
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(witch, keep, rat), withTurn(10, 1, "end"))
	if got := doomedFuelRank(t, heuristic.DefaultConfig(), v, cardID(2), []string{cardID(10)}); got != 1 {
		t.Errorf("the Rat does not rank below an unthreatened Apothecary (%d), want it to", got)
	}
}
