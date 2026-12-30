package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

const kozileksReturn = "Cast Kozilek's Return"

// TestSweepReadsDamageDoublers is #9175's window: an opponent's Sawhorn
// Nemesis has chosen the bot, so Kozilek's Return for 2 kills its 3/4
// commander and both of its 3/3 Displacers.
func TestSweepReadsDamageDoublers(t *testing.T) {
	in := loadWindow(t, "9175-return-under-nemesis")
	// The window is an opponent's precombat main, where #9818's
	// SweepWaitsForMyUntap holds the Return for that opponent's attack or
	// the end step before the bot's turn. This test is about the price,
	// so the hold is off throughout.
	on := DefaultConfig()
	on.SweepWaitsForMyUntap = false
	if got := decideLabel(t, on, in); got == kozileksReturn {
		t.Error("cast a sweep that is doubled at the bot's own creatures")
	}
	off := on
	off.SweepReadsDamageDoublers = false
	if got := decideLabel(t, off, in); got != kozileksReturn {
		t.Errorf("switch off: chose %q, want %q as before", got, kozileksReturn)
	}
	// With no Nemesis choosing the bot, its board lives and the sweep is
	// cast.
	st := NewWithConfig(on).newState(in)
	for i := range in.View.Battlefield.Cards {
		if c := &in.View.Battlefield.Cards[i]; c.ChosenPlayerID == st.me {
			c.ChosenPlayerID = ""
		}
	}
	if got := decideLabel(t, on, in); got != kozileksReturn {
		t.Errorf("the bot not chosen: chose %q, want %q", got, kozileksReturn)
	}
}

// Two doublers are ×4, a -N/-N sweep and another seat's creatures are not
// doubled, and an indestructible creature lives.
func TestSweepDamageDoubledPerController(t *testing.T) {
	in := loadWindow(t, "9175-return-under-nemesis")
	st := NewWithConfig(DefaultConfig()).newState(in)
	chosenTwice, chosenOnce, never := in.View.Seats[0].ID, in.View.Seats[2].ID, in.View.Seats[3].ID
	damage := &protocol.SweepView{Matches: "creatures", How: "damage", Amount: 2}
	minus := &protocol.SweepView{Matches: "creatures", How: "minus", Amount: 2}
	for _, c := range []struct {
		name      string
		seat      string
		toughness int
		sweep     *protocol.SweepView
		abilities []string
		want      float64
	}{
		{"chosen twice, 8 damage", chosenTwice, 8, damage, nil, 1},
		{"chosen twice, 9 toughness", chosenTwice, 9, damage, nil, 0},
		{"chosen once, 4 damage", chosenOnce, 4, damage, nil, 1},
		{"chosen once, 5 toughness", chosenOnce, 5, damage, nil, 0},
		{"never chosen, 2 damage", never, 3, damage, nil, 0},
		{"-2/-2 is not damage", chosenOnce, 4, minus, nil, 0},
		{"indestructible", chosenOnce, 4, damage, []string{"indestructible"}, 0},
	} {
		body := &protocol.CardView{InstanceID: "x", TypeLine: "Creature", Power: 1, Toughness: c.toughness,
			Controller: c.seat, Abilities: c.abilities}
		if got := st.sweepShare(body, c.sweep, 0); got != c.want {
			t.Errorf("%s: sweepShare = %v, want %v", c.name, got, c.want)
		}
		if got := st.sweepRemoves(body, c.sweep, never, 0); got != c.want {
			t.Errorf("%s: sweepRemoves = %v, want %v", c.name, got, c.want)
		}
	}
}

// A declared damage pick is doubled at the chosen player's creature, the
// bot's own included, and nowhere else.
func TestPickReadsDamageDoublers(t *testing.T) {
	in := loadWindow(t, "9175-return-under-nemesis")
	off := DefaultConfig()
	off.PickReadsDamageDoublers = false
	price := func(cfg Config, name string, dmg int) float64 {
		p := NewWithConfig(cfg)
		st := p.newState(in)
		for _, c := range st.bf {
			if c.Name == name {
				v, ok := p.damageCardValue(st, c.InstanceID, dmg, nil)
				if !ok {
					t.Fatalf("%s is not priced", name)
				}
				return v
			}
		}
		t.Fatalf("no %s", name)
		return 0
	}
	// Omo is a 2/6 under two doublers: 2 damage deals 8.
	if on, was := price(DefaultConfig(), "Omo, Queen of Vesuva", 2), price(off, "Omo, Queen of Vesuva", 2); on <= was {
		t.Errorf("2 damage at the 2/6 it kills is worth %.2f, %.2f undoubled", on, was)
	}
	if on, was := price(DefaultConfig(), "Omo, Queen of Vesuva", 1), price(off, "Omo, Queen of Vesuva", 1); on != was {
		t.Errorf("1 damage, 4 after doubling, doesn't kill the 2/6: worth %.2f, want %.2f", on, was)
	}
	if on, was := price(DefaultConfig(), "Ulalek, Fused Atrocity", 2), price(off, "Ulalek, Fused Atrocity", 2); on >= 0 || was != 0 {
		t.Errorf("2 damage at the bot's own 3/4 is worth %.2f (%.2f undoubled), want a loss (0)", on, was)
	}
}

// Damage already on the stack at a doubled creature dooms it at half its
// toughness.
func TestStackDamageDoubledAtItsPick(t *testing.T) {
	for _, on := range []bool{true, false} {
		in := loadWindow(t, "9175-return-under-nemesis")
		cfg := DefaultConfig()
		cfg.PickReadsDamageDoublers = on
		st := NewWithConfig(cfg).newState(in)
		var ulalek *protocol.CardView
		for _, c := range st.bf {
			if c.Name == "Ulalek, Fused Atrocity" {
				ulalek = c
			}
		}
		bolt := &protocol.CardView{InstanceID: "shock", Name: "Shock", TypeLine: "Instant",
			Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Damage: 2}}}}
		st.stack[bolt.InstanceID] = bolt
		st.view.StackItems = []protocol.StackItemView{{ID: "shock", Kind: "spell", SourceCardID: bolt.InstanceID,
			Controller: in.View.Seats[0].ID, Targets: []protocol.TargetRefView{{Kind: "card", ID: ulalek.InstanceID}}}}
		if got := st.doomedOnStack(ulalek, true, true); got != on {
			t.Errorf("switch %v: a Shock dooms the doubled 3/4 = %v", on, got)
		}
	}
}
