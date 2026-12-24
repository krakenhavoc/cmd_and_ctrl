package heuristic

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

var seatA, seatB, seatC = uuid.UUID{15: 1}, uuid.UUID{15: 2}, uuid.UUID{15: 3}

// deathBoard is the bot (seatA) against two opponents in its main phase, with
// the state read off it.
func deathBoard(t *testing.T, p *Policy, life [3]int, hand []protocol.CardView, bf ...protocol.CardView) *state {
	t.Helper()
	v := protocol.GameView{Turn: protocol.TurnView{Seq: 9, Number: 9, Step: "precombat_main"}}
	for i, id := range []uuid.UUID{seatA, seatB, seatC} {
		v.Seats = append(v.Seats, protocol.PlayerView{ID: id.String(), Seat: i, Life: life[i]})
	}
	v.Seats[0].Hand = protocol.ZoneView{Kind: "hand", Count: len(hand), Cards: hand}
	v.Battlefield = protocol.ZoneView{Kind: "battlefield", Cards: bf}
	return p.newState(aiseat.Input{View: v, Seat: seatA})
}

func deathBody(id string, seat uuid.UUID, rows ...protocol.PurposeView) protocol.CardView {
	controller := seat.String()
	c := protocol.CardView{InstanceID: id, Name: id, Owner: controller, Controller: controller,
		TypeLine: "Creature — Human", Power: 2, Toughness: 2, KnownByYou: true}
	for i := range rows {
		c.AbilityRows = append(c.AbilityRows, protocol.AbilityRowView{Kind: "triggered", Label: "dies", Purpose: &rows[i]})
	}
	return c
}

var destroyAll = []protocol.SweepView{{Matches: "creatures", How: "destroy"}}

// #6699: a sweep's own drains count a "when this dies" drain, one seat for
// each target drain, and call no kill a free save, a seat that takes no
// damage or an opponent's own life gain would undo.
func TestOwnSweepDrainValueCounts(t *testing.T) {
	cfg := DefaultConfig()
	p := NewWithConfig(cfg)
	drain := protocol.PurposeView{DeathPayoff: true, DeathPayoffAnyCreature: true, LoseLifeEachOpponent: 1}
	target := protocol.PurposeView{DeathPayoff: true, DeathPayoffAnyCreature: true, Targets: &[]protocol.TargetPurposeView{{LifeLoss: 1}}}
	gain := protocol.PurposeView{DeathPayoff: true, DeathPayoffAnyCreature: true, LifeGain: 1}
	dies := protocol.PurposeView{Fires: "self_dies", LoseLifeEachOpponent: 5}

	value := func(life [3]int, edit func(*state), bf ...protocol.CardView) float64 {
		st := deathBoard(t, p, life, nil, bf...)
		if edit != nil {
			edit(st)
		}
		v, _ := p.ownSweepDrainValue(st, destroyAll, 0, nil)
		return v
	}
	far, near := [3]int{40, 30, 30}, [3]int{40, 2, 30}

	if got, want := value(far, nil, deathBody("kokusho", seatA, dies)), 10*cfg.DamageToOpponent; got != want {
		t.Errorf("a 'when this dies' drain of 5 on two opponents = %v, want %v", got, want)
	}
	if got, want := value(far, nil, deathBody("artist", seatA, target), deathBody("x", seatB)), 2*cfg.DamageToOpponent; got != want {
		t.Errorf("a target drain on two tied opponents = %v, want one seat's %v", got, want)
	}
	if got := value(near, nil, deathBody("artist", seatA, drain), deathBody("x", seatC)); got < cfg.LethalBonus {
		t.Errorf("two deaths at 2 life = %v, want a kill", got)
	}
	if got := value(near, nil, deathBody("artist", seatA, drain), deathBody("theirs", seatB, gain)); got >= cfg.LethalBonus {
		t.Errorf("b gains a life for each death, but the drain still counts as a kill: %v", got)
	}
	shielded := func(st *state) { st.evals[seatB.String()].NoDamage = true }
	if got := value(near, shielded, deathBody("artist", seatA, drain), deathBody("x", seatC)); got >= cfg.LethalBonus {
		t.Errorf("b takes no damage, but the drain still counts as a kill: %v", got)
	}
}

// #6699: the sweep in hand counts the drain's own death once, wherever it
// is, and only when the sweep kills it.
func TestHeldSweepCountsTheDrainOnce(t *testing.T) {
	p := NewWithConfig(DefaultConfig())
	sweep := func(s protocol.SweepView) []protocol.CardView {
		return []protocol.CardView{{InstanceID: "wipe", Name: "wipe", Owner: seatA.String(), Controller: seatA.String(), TypeLine: "Sorcery",
			ManaCost: "{0}", KnownByYou: true, Purpose: &protocol.PurposeView{Sweep: &s}}}
	}
	artist := deathBody("artist", seatA)
	foes := []protocol.CardView{deathBody("x", seatB), deathBody("y", seatB), deathBody("z", seatC)}
	for i := range foes {
		foes[i].Power, foes[i].Toughness = 5, 2
	}
	for _, tc := range []struct {
		name string
		s    protocol.SweepView
		out  bool
		self bool
	}{
		{"cast before it", destroyAll[0], false, true},
		{"already out", destroyAll[0], true, true},
		{"too small to kill it", protocol.SweepView{Matches: "creatures", How: "damage", Amount: 2}, false, false},
	} {
		c := artist
		if !tc.self {
			c.Toughness = 4
		}
		bf := foes
		if tc.out {
			bf = append([]protocol.CardView{c}, foes...)
		}
		st := deathBoard(t, p, [3]int{40, 40, 40}, sweep(tc.s), bf...)
		own, all, self := st.heldSweepDeaths(p.cfg, &c)
		if own != 0 || all != 3 || self != tc.self {
			t.Errorf("%s: own %d, all %d, self %v; want 0, 3, %v", tc.name, own, all, self, tc.self)
		}
	}
}
