package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// Constable Odo's stun away from low life: Vein Ripper's ward asks for a
// creature, so the pick is worth its price less the bot's cheapest one.
func TestAWardPaidWithACreatureIsChargedToItsTarget(t *testing.T) {
	in := loadStrengthPosition(t, odoStun)
	seatOf(t, &in, in.Seat.String()).Life = 30
	value := func(cfg Config, name string) float64 {
		p := NewWithConfig(cfg)
		st := p.newState(in)
		for _, m := range in.Moves {
			if m.Label == "target creature an opponent controls targeting "+name {
				v, _ := p.valueOfChoice(st, m)
				return v
			}
		}
		t.Fatalf("no move at %s", name)
		return 0
	}
	off := switchedOff(func(c *Config) { c.ChargeWardCost = false })
	if on, was := value(DefaultConfig(), "Vein Ripper"), value(off, "Vein Ripper"); on >= was-3 || on < 0 {
		t.Errorf("Vein Ripper is worth %.2f with its ward charged and %.2f without; want a creature's worth less, and not below nothing", on, was)
	}
	// Guard: no ward, no charge.
	if on, was := value(DefaultConfig(), "Memory Guardian"), value(off, "Memory Guardian"); on != was {
		t.Errorf("Memory Guardian has no ward, and its price went from %.2f to %.2f", was, on)
	}
}

func TestWardChargeByCost(t *testing.T) {
	in := loadStrengthPosition(t, odoStun)
	seatOf(t, &in, in.Seat.String()).Life = 30
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	foe := *permanentNamed(t, &in, "Kiln Fiend")
	charge := func(row string) (float64, bool) {
		c := foe
		c.Abilities = nil
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: row}}
		return p.wardCharge(st, &c, "")
	}
	for _, row := range []string{"Ward, sacrifice a creature", "Ward—Pay 3 life."} {
		if v, ok := charge(row); v <= 0 || !ok {
			t.Errorf("%q charged %.2f (payable %v), want a cost", row, v, ok)
		}
	}
	// Mana is ward_targets.go's, and a row that is not a ward is no ward.
	for _, row := range []string{"Ward {2}", "When this dies, sacrifice a creature"} {
		if v, ok := charge(row); v != 0 || !ok {
			t.Errorf("%q charged %.2f (payable %v), want nothing", row, v, ok)
		}
	}
	for id, c := range st.bf {
		if c.Controller == st.me && isCreature(c) {
			delete(st.bf, id)
		}
	}
	if _, ok := charge("Ward, sacrifice a creature"); ok {
		t.Error("a ward that asks for a creature is payable with none")
	}
	mine := foe
	mine.Controller = st.me
	mine.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Ward—Pay 3 life."}}
	if v, _ := p.wardCharge(st, &mine, ""); v != 0 {
		t.Errorf("the bot's own ward charged it %.2f", v)
	}
}
