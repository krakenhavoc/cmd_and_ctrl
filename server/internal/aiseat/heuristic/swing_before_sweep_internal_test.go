package heuristic

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestSweepWaitsForItsDoomedAttackers is #8117's window, seed 9900207
// round 8 (judged-48b22780-1594-s2): Fumigate destroys all six creatures
// this seat can attack with, and seat 0 has no untapped creature that
// can block the Vampire Demon or the Bird. Fumigate waits for the second
// main phase, the land drop goes first, and the six are remembered for
// the turn.
func TestSweepWaitsForItsDoomedAttackers(t *testing.T) {
	in := loadStrengthInput(t, "judged-48b22780-1594-s2")
	p := NewWithConfig(DefaultConfig())
	d, err := p.Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if got := in.Moves[d.Index].Label; got != "Play Swamp" || !strings.Contains(d.Reason, "waits for the second main phase") {
		t.Errorf("chose %q (%s), want the land drop with Fumigate put off", got, d.Reason)
	}
	st := p.newState(in)
	var names []string
	if p.swing != nil {
		for id := range p.swing.doomed {
			names = append(names, st.bf[id].Name)
		}
	}
	if len(names) != 6 || p.swing.name != "Fumigate" {
		t.Errorf("remembered %v, want Fumigate and its six attackers", names)
	}
	off := DefaultConfig()
	off.SwingBeforeSweep = false
	d, err = NewWithConfig(off).Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if got := in.Moves[d.Index].Label; got != "Cast Fumigate" {
		t.Errorf("SwingBeforeSweep off chose %q; the window no longer shows the difference (want Fumigate)", got)
	}
}

// TestSweepLeavesASurvivorItsBlockersCleared pins the rule's first
// condition on the same window with Clavileño made indestructible (as
// Anya, Merciless Angel was under Austere Command in 9900100 round 6): a
// creature that lives through the sweep wants it first, so it is cast
// now.
func TestSweepLeavesASurvivorItsBlockersCleared(t *testing.T) {
	in := loadStrengthInput(t, "judged-48b22780-1594-s2")
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	idx := -1
	for i, m := range in.Moves {
		if m.Label == "Cast Fumigate" {
			idx = i
		}
	}
	if idx < 0 {
		t.Fatal("no Fumigate on offer")
	}
	st.generalVals = make([]float64, len(in.Moves))
	st.generalVals[idx] = 10
	if _, ok := p.swingBeforeSweep(st, in.Moves, aiseat.Decision{Index: idx}); !ok {
		t.Fatal("Fumigate is not put off before the change; the test shows nothing")
	}
	for i := range st.view.Battlefield.Cards {
		if c := &st.view.Battlefield.Cards[i]; c.Controller == st.me && c.Name == "Clavileño, First of the Blessed" {
			c.Abilities = append(c.Abilities, "Indestructible")
		}
	}
	if _, ok := p.swingBeforeSweep(st, in.Moves, aiseat.Decision{Index: idx}); ok || p.swing != nil {
		t.Errorf("put Fumigate off with an indestructible attacker that lives through it")
	}
}

// TestDoomedCreaturesSwingFirst is a declare-attackers window from a
// replay of seed 9900102 round 6 (seq 1121), after Austere Command was
// put off: with the seat's creatures remembered, one attacks before any
// other attack plan, and a memo from another turn sends nothing.
func TestDoomedCreaturesSwingFirst(t *testing.T) {
	f, err := os.Open("testdata/swing-before-sweep-4f89cd51-1121-s2.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	var pos struct {
		Input aiseat.Input `json:"input"`
	}
	if err := json.NewDecoder(zr).Decode(&pos); err != nil {
		t.Fatal(err)
	}
	in := pos.Input
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	doomed := map[string]bool{}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me && isCreature(c) {
			doomed[c.InstanceID] = true
		}
	}
	p.swing = &sweepSwing{seat: st.me, turn: st.turn, doomed: doomed}
	d, err := p.Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(in.Moves[d.Index].Label, "Attack ") || !strings.Contains(d.Reason, "my own sweep removes it") {
		t.Errorf("chose %q (%s), want a doomed attacker sent", in.Moves[d.Index].Label, d.Reason)
	}
	// A memo from another turn is stale.
	p = NewWithConfig(DefaultConfig())
	p.swing = &sweepSwing{seat: st.me, turn: st.turn - 1, doomed: doomed}
	d, err = p.Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(d.Reason, "my own sweep removes it") {
		t.Errorf("a stale memo sent %q", in.Moves[d.Index].Label)
	}
}

// decideOn is the label NewWithConfig(cfg) picks, and the policy after it.
func decideOn(t *testing.T, cfg Config, in aiseat.Input) (string, *Policy) {
	t.Helper()
	p := NewWithConfig(cfg)
	d, err := p.Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	return in.Moves[d.Index].Label, p
}

// Two sure damage is not worth the wait: these labelled wipes are cast now.
func TestSweepIsCastNowForTwoSureDamage(t *testing.T) {
	for id, want := range map[string]string{
		"judged-8e410fd4-1052-s1":     "Cast Deadly Tempest",
		"judged-f946faf5-1108-s1":     "Cast Day of Judgment",
		"plan-sweep-f1022c92-2018-s0": "Cast Austere Command",
	} {
		got, p := decideOn(t, DefaultConfig(), loadStrengthInput(t, id))
		if !strings.HasPrefix(got, want) || p.swing != nil {
			t.Errorf("%s: chose %q, want %q now", id, got, want)
		}
	}
}

// After the attack the sweep is cast over a pass or another spend, combat
// spends no mana before it, and a free move is left alone.
func TestSweepPutOffIsKept(t *testing.T) {
	in := loadStrengthInput(t, "judged-48b22780-1594-s2")
	// An encore from the graveyard (seed 8117520): its source is no
	// permanent and the move states no mana.
	in.Moves = append(in.Moves, legal.Move{Kind: legal.KindActivate, Label: "Encore",
		Params: json.RawMessage(`{"source_card_id":"not-on-the-battlefield"}`)})
	idx := map[string]int{}
	for i, m := range in.Moves {
		idx[m.Label] = i
	}
	at := func(step string, sorcery bool, val float64, pick string) string {
		p := NewWithConfig(DefaultConfig())
		st := p.newState(in)
		st.step, st.sorcerySpeed = step, sorcery
		st.generalVals = make([]float64, len(in.Moves))
		st.generalVals[idx["Cast Fumigate"]] = val
		id := decode[castParams](in.Moves[idx["Cast Fumigate"]].Params).InstanceID
		p.swing = &sweepSwing{seat: st.me, turn: st.turn, card: id, name: "Fumigate"}
		d, _ := p.keepSweepAfterSwing(st, in.Moves, aiseat.Decision{Index: idx[pick]})
		return in.Moves[d.Index].Label
	}
	for _, c := range []struct {
		step, pick, want string
		sorcery          bool
		val              float64
	}{
		{"postcombat_main", "Pass priority", "Cast Fumigate", true, 10},
		{"postcombat_main", "Cast Mimic Vat", "Cast Fumigate", true, 10},
		{"postcombat_main", "Encore", "Cast Fumigate", true, 10},
		{"postcombat_main", "Play Swamp", "Play Swamp", true, 10},
		{"postcombat_main", "Pass priority", "Pass priority", true, 0},
		{"declare_blockers", "Cast Mimic Vat", "Pass priority", false, 10},
		{"end", "Cast Mimic Vat", "Cast Mimic Vat", false, 10},
	} {
		if got := at(c.step, c.sorcery, c.val, c.pick); got != c.want {
			t.Errorf("%s, sweep priced %v, pick %q: made %q, want %q", c.step, c.val, c.pick, got, c.want)
		}
	}
}

// A creature whose {T} ability may pay for the sweep stays home, and a
// taxed seat is no sure damage.
func TestSureSwingLeavesOutTappersAndTaxedSeats(t *testing.T) {
	in := loadStrengthInput(t, "judged-48b22780-1594-s2")
	i := -1
	for j, m := range in.Moves {
		if m.Label == "Cast Fumigate" {
			i = j
		}
	}
	fires := func(edit func(st *state)) bool {
		p := NewWithConfig(DefaultConfig())
		st := p.newState(in)
		st.generalVals = make([]float64, len(in.Moves))
		st.generalVals[i] = 10
		edit(st)
		_, ok := p.swingBeforeSweep(st, in.Moves, aiseat.Decision{Index: i})
		return ok
	}
	if !fires(func(*state) {}) {
		t.Fatal("the window does not fire")
	}
	if fires(func(st *state) {
		for j := range st.view.Battlefield.Cards {
			if c := &st.view.Battlefield.Cards[j]; c.Controller == st.me && isCreature(c) {
				c.ManaAbilities = []protocol.ManaAbilityView{{TapCost: true}}
			}
		}
	}) {
		t.Error("counted attackers whose mana may pay for the sweep")
	}
	if fires(func(st *state) {
		st.view.Turn.AttackTargets = nil
		for _, o := range st.opps {
			st.view.Turn.AttackTargets = append(st.view.Turn.AttackTargets, protocol.AttackTargetView{ID: o.ID, Tax: "{2}"})
		}
	}) {
		t.Error("counted damage at seats with an attack tax")
	}
}
