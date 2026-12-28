package heuristic

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_lifelink_gain_internal_test.go pins blockLifelinkGain (#9600,
// Config.BlockLifelinkGain): what a lifelink blocker gains, and when the
// damage it would deal never lands.

func lifelinkGainOf(t *testing.T, cfg Config, atk protocol.CardView, blockers ...protocol.CardView) int {
	t.Helper()
	return lifelinkGainAt(t, cfg, true, atk, blockers...)
}

func lifelinkGainAt(t *testing.T, cfg Config, dying bool, atk protocol.CardView, blockers ...protocol.CardView) int {
	t.Helper()
	me := uuid.New()
	v := planSeatView(me, blockers)
	opp := uuid.NewString()
	v.Seats = append(v.Seats, protocol.PlayerView{ID: opp, Life: 40})
	atk.InstanceID, atk.Controller, atk.Owner = uuid.NewString(), opp, opp
	atk.Tapped, atk.AttackingTarget = true, me.String()
	v.Battlefield.Cards = append(v.Battlefield.Cards, atk)
	p := NewWithConfig(cfg)
	st := p.newState(aiseat.Input{Seat: me, View: v})
	var gang []*protocol.CardView
	for i := range v.Battlefield.Cards {
		if c := &v.Battlefield.Cards[i]; c.Controller == me.String() {
			gang = append(gang, c)
		}
	}
	return p.blockLifelinkGain(st, st.bf[atk.InstanceID], gang, gang, dying)
}

func llCreature(name string, power, tough int, kw ...string) protocol.CardView {
	return protocol.CardView{Name: name, TypeLine: "Creature — Test", Power: power, Toughness: tough, Abilities: kw}
}

func TestBlockLifelinkGain(t *testing.T) {
	cases := []struct {
		name     string
		atk      protocol.CardView
		blockers []protocol.CardView
		want     int
	}{
		{"a lifelinker gains all the damage it deals, past the attacker's toughness",
			llCreature("Human", 1, 1), []protocol.CardView{llCreature("Wurmcoil Engine", 6, 6, "deathtouch", "lifelink")}, 6},
		{"a lifelinker that dies blocking still deals its damage",
			llCreature("Beast", 5, 5), []protocol.CardView{llCreature("Vampire", 2, 2, "lifelink")}, 2},
		{"a creature without lifelink gains nothing",
			llCreature("Human", 1, 1), []protocol.CardView{llCreature("Felix Five-Boots", 5, 4, "menace")}, 0},
		{"a first striker kills the lifelinker before it deals damage",
			llCreature("Knight", 3, 3, "first strike"), []protocol.CardView{llCreature("Vampire", 2, 2, "lifelink")}, 0},
		{"a first striker that does not kill it: the lifelinker still strikes",
			llCreature("Knight", 2, 2, "first strike"), []protocol.CardView{llCreature("Wall", 1, 5, "lifelink")}, 1},
		{"another blocker's first strike kills the attacker first",
			llCreature("Bear", 2, 2), []protocol.CardView{llCreature("Lancer", 3, 3, "first strike"), llCreature("Vampire", 2, 2, "lifelink")}, 0},
		{"a double striker that kills in the first-strike step hits once",
			llCreature("Bear", 2, 2), []protocol.CardView{llCreature("Aurelia", 4, 4, "double strike", "lifelink")}, 4},
		{"a double striker that does not kill hits twice",
			llCreature("Wurm", 10, 10), []protocol.CardView{llCreature("Aurelia", 4, 4, "double strike", "lifelink")}, 8},
		{"a lifelinker with no power deals nothing",
			llCreature("Bear", 2, 2), []protocol.CardView{llCreature("Wall", 0, 4, "lifelink")}, 0},
	}
	for _, c := range cases {
		if got := lifelinkGainOf(t, DefaultConfig(), c.atk, c.blockers...); got != c.want {
			t.Errorf("%s: gain %d, want %d", c.name, got, c.want)
		}
	}
	off := DefaultConfig()
	off.BlockLifelinkGain = false
	if got := lifelinkGainOf(t, off, llCreature("Human", 1, 1), llCreature("Wurmcoil Engine", 6, 6, "lifelink")); got != 0 {
		t.Errorf("switch off: gain %d, want 0", got)
	}
}

// A white attacker with protection from white takes no damage from a
// white lifelinker, which gains nothing (CR 702.16e, 702.15b).
func TestBlockLifelinkGainProtection(t *testing.T) {
	knight := llCreature("Knight", 2, 2)
	knight.Protection = []protocol.ProtectionView{{Kind: "color", Value: "W"}}
	angel := llCreature("Angel", 3, 3, "lifelink")
	angel.Colors = []string{"W"}
	if got := lifelinkGainOf(t, DefaultConfig(), knight, angel); got != 0 {
		t.Errorf("gain %d from a blocker the attacker is protected from, want 0", got)
	}
}

// At a comfortable total a lifelinker the block loses gains nothing in its
// price: Wurmcoil Engine trading with a 1/1 deathtouch Rat is priced by the
// bodies, not by its 6 life. One that lives keeps its gain.
func TestBlockLifelinkGainOfALostBlockerOnlyWhileDesperate(t *testing.T) {
	rats := llCreature("Typhoid Rats", 1, 1, "deathtouch")
	wurmcoil := llCreature("Wurmcoil Engine", 6, 6, "deathtouch", "lifelink")
	if got := lifelinkGainAt(t, DefaultConfig(), false, rats, wurmcoil); got != 0 {
		t.Errorf("a trade at a comfortable total: gain %d, want 0", got)
	}
	if got := lifelinkGainAt(t, DefaultConfig(), true, rats, wurmcoil); got != 6 {
		t.Errorf("a trade while desperate: gain %d, want 6", got)
	}
	if got := lifelinkGainAt(t, DefaultConfig(), false, llCreature("Human", 1, 1), wurmcoil); got != 6 {
		t.Errorf("a free kill at a comfortable total: gain %d, want 6", got)
	}
}
