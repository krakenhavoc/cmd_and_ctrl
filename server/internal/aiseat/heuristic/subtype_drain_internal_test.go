package heuristic

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #8385: Malakir Bloodwitch's drain counts the bot's Vampires.

// bloodwitchInput is championInput with the Champion of Dusk in hand
// turned into Malakir Bloodwitch carrying its declaration: keep Vampires
// left on the bot's battlefield (all 16 when keep is negative).
func bloodwitchInput(t *testing.T, keep int) aiseat.Input {
	t.Helper()
	in := championInput(t, keep)
	me := in.Seat.String()
	for i := range in.View.Seats {
		s := &in.View.Seats[i]
		if s.ID != me {
			continue
		}
		for j := range s.Hand.Cards {
			if c := &s.Hand.Cards[j]; c.Name == "Champion of Dusk" {
				c.Name = "Malakir Bloodwitch"
				c.TypeLine = "Creature — Vampire Shaman"
				c.Purpose = &protocol.PurposeView{SubtypeDrain: "Vampire"}
			}
		}
	}
	return in
}

func bloodwitch(t *testing.T, cfg Config, keep int) (*Policy, *state, *protocol.CardView) {
	t.Helper()
	p := NewWithConfig(cfg)
	st := p.newState(bloodwitchInput(t, keep))
	for _, c := range st.mine {
		if c.Name == "Malakir Bloodwitch" {
			return p, st, c
		}
	}
	t.Fatal("no Malakir Bloodwitch in hand")
	return nil, nil, nil
}

func TestMalakirBloodwitchDrainsByTheVampires(t *testing.T) {
	for _, tc := range []struct{ keep, want int }{{0, 1}, {3, 4}, {-1, 17}} {
		p, st, bw := bloodwitch(t, DefaultConfig(), tc.keep)
		if got := p.subtypeDrain(st, bw); got != tc.want {
			t.Errorf("beside %d other Vampires the drain is %d, want %d (the Bloodwitch counts itself)", tc.keep, got, tc.want)
		}
	}
	p, st, bw := bloodwitch(t, DefaultConfig(), 0)
	alone, _ := p.xDrainCastValue(st, bw, 0)
	p3, st3, bw3 := bloodwitch(t, DefaultConfig(), 3)
	three, _ := p3.xDrainCastValue(st3, bw3, 0)
	if alone <= 0 || three <= alone {
		t.Errorf("drain price %.2f alone, %.2f beside three Vampires: want more beside them", alone, three)
	}
	off := DefaultConfig()
	off.PriceSubtypeDrains = false
	po, sto, bwo := bloodwitch(t, off, 3)
	if v, _ := po.xDrainCastValue(sto, bwo, 0); v != 0 || po.subtypeDrain(sto, bwo) != 0 {
		t.Errorf("switch off: the drain is priced at %.2f", v)
	}
	if !DefaultConfig().PriceSubtypeDrains || BaselineConfig().PriceSubtypeDrains {
		t.Error("want PriceSubtypeDrains on in DefaultConfig, off in BaselineConfig")
	}
}

func TestMalakirBloodwitchIsDeclaredOnlyOnTheCardPrice(t *testing.T) {
	// The declaration alone does not drop the cast's proxy price: the
	// drain is added beside it (protocol.PurposeView.Priced).
	pv := &protocol.PurposeView{SubtypeDrain: "Vampire"}
	if pv.Priced() {
		t.Error("a card that declares only a SubtypeDrain reads as Priced, so its cast would lose the body price it had")
	}
}

func TestMalakirBloodwitchGoesAfterTheWindowsVampires(t *testing.T) {
	p, st, bw := bloodwitch(t, DefaultConfig(), 0)
	vamp := &protocol.CardView{InstanceID: "v", Name: "Vampire Interloper", TypeLine: "Creature — Vampire Scout"}
	elf := &protocol.CardView{InstanceID: "e", Name: "Llanowar Elves", TypeLine: "Creature — Elf Druid"}
	c := &planCandidate{card: bw}
	if !p.orderSubtypeDrainLast(st, c, []*planCandidate{c, {card: vamp}}) || c.class != planCountedDrawClass {
		t.Error("beside a castable Vampire the Bloodwitch should go last")
	}
	c = &planCandidate{card: bw}
	if p.orderSubtypeDrainLast(st, c, []*planCandidate{c, {card: elf}}) {
		t.Error("an Elf adds nothing to the drain")
	}
	off := DefaultConfig()
	off.PriceSubtypeDrains = false
	po, sto, bwo := bloodwitch(t, off, 0)
	c = &planCandidate{card: bwo}
	if po.orderSubtypeDrainLast(sto, c, []*planCandidate{c, {card: vamp}}) {
		t.Error("switch off: the Bloodwitch is ordered")
	}
}

// TestMalakirBloodwitchGoesLastOnItsWindow is the strength position
// tribe-drain-90a3b57d-1883-s1 (seed 8386000's table, turn 11): twelve
// mana, no Vampire out and six castable Vampires in hand. Leading with
// the Bloodwitch drains each opponent 1; the bot casts a Vampire first,
// and with PriceSubtypeDrains off it leads with the Bloodwitch.
func TestMalakirBloodwitchGoesLastOnItsWindow(t *testing.T) {
	in := loadStrengthInput(t, "tribe-drain-90a3b57d-1883-s1")
	pick := func(cfg Config) string {
		d, err := NewWithConfig(cfg).Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		return in.Moves[d.Index].Label
	}
	if got := pick(DefaultConfig()); got == "Cast Malakir Bloodwitch" {
		t.Errorf("the Bloodwitch was cast before the Vampires it counts")
	}
	off := DefaultConfig()
	off.PriceSubtypeDrains = false
	if got := pick(off); got != "Cast Malakir Bloodwitch" {
		t.Errorf("switch off: %q, want the Bloodwitch first, as before #8385", got)
	}
}
