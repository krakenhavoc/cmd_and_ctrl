package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// lasting_fuel_test.go is Config.FuelReadsLastingBody's guards (#9463); its
// board is aiseat/annihilator_shrunk_commander_bot_test.go.

func fuelPrice(v protocol.GameView, id string, mut func(*heuristic.Config)) float64 {
	cfg := heuristic.DefaultConfig()
	if mut != nil {
		mut(&cfg)
	}
	return heuristic.NewWithConfig(cfg).CostFuelPrice(aiseat.Input{View: v, Seat: seatID(0)})(legal.TargetCandidate{ID: uuid.MustParse(id)})
}

func noLastingFuel(c *heuristic.Config) { c.FuelReadsLastingBody = false }

// shrunkUlalek is the 2/5 commander at -2/1 until end of turn.
func shrunkUlalek(c *protocol.CardView) {
	c.IsCommander, c.NegativePower = true, -2
	c.TemporaryPower, c.TemporaryToughness = -4, -4
}

// Guard: a shrunk commander that removal on the stack will take anyway is
// still the first thing to give up.
func TestShrunkCommanderThatIsDyingIsStillFuel(t *testing.T) {
	spell, item := exileSpell(1, cardID(90), "Swords to Plowshares", cardID(1))
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(creature(cardID(1), 0, "Ulalek, Fused Atrocity", 0, 1, shrunkUlalek), land(cardID(2), 0)),
		withStack(spell), withStackItems(item), withTurn(8, 1, "declare_attackers"))
	if u, l := fuelPrice(v, cardID(1), nil), fuelPrice(v, cardID(2), nil); u >= l {
		t.Errorf("Ulalek being exiled costs %.2f and a land %.2f, want Ulalek the cheaper", u, l)
	}
}

// Its price is the unshrunk body's, and a commander's recast on top grows
// with the tax.
func TestLastingFuelReadsTheBodyAndTheTax(t *testing.T) {
	board := func(casts int, opts ...cardOpt) protocol.GameView {
		s := newSeat(0)
		if casts > 0 {
			s.CommanderCasts = map[string]int{cardID(1): casts}
		}
		return newView([]protocol.PlayerView{s, newSeat(1)},
			withBattlefield(creature(cardID(1), 0, "Ulalek, Fused Atrocity", 2, 5, opts...)), withTurn(8, 1, "declare_attackers"))
	}
	shrunk := func(c *protocol.CardView) {
		c.Power, c.Toughness = 0, 1
		shrunkUlalek(c)
	}
	commander := func(c *protocol.CardView) { c.IsCommander = true }
	whole, small := fuelPrice(board(0, commander), cardID(1), nil), fuelPrice(board(0, shrunk), cardID(1), nil)
	if whole != small {
		t.Errorf("shrunk until end of turn Ulalek costs %.2f and unshrunk %.2f, want the same", small, whole)
	}
	if plain := fuelPrice(board(0), cardID(1), nil); whole <= plain {
		t.Errorf("the commander costs %.2f and the same body %.2f, want the commander dearer", whole, plain)
	}
	if again := fuelPrice(board(2, commander), cardID(1), nil); again <= whole {
		t.Errorf("cast twice it costs %.2f, never cast %.2f, want the tax charged", again, whole)
	}
	if off := fuelPrice(board(0, shrunk), cardID(1), noLastingFuel); off >= small {
		t.Errorf("switch off: %.2f, on %.2f, want the switch to raise it", off, small)
	}
}

// Guard: a temporary growth keeps its price.
func TestTemporaryGrowthKeepsItsFuelPrice(t *testing.T) {
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(creature(cardID(1), 0, "Grown Bear", 5, 5, func(c *protocol.CardView) { c.TemporaryPower, c.TemporaryToughness = 3, 3 })),
		withTurn(8, 1, "declare_attackers"))
	if on, off := fuelPrice(v, cardID(1), nil), fuelPrice(v, cardID(1), noLastingFuel); on != off {
		t.Errorf("grown Bear %.2f with the switch on and %.2f with it off, want the same", on, off)
	}
}
