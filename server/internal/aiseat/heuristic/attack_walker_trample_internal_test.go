package heuristic

import (
	"context"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_walker_trample_internal_test.go pins Config.TramplersKillWalkers
// (#9180) on its window: Kalonian Hydra, 4/4 until its attack doubles its
// counters, beside Elspeth on 4 loyalty behind three 1/1 Soldiers.

const (
	hydraPosition = "judged-56f760f3-1124-s0"
	hydraName     = "Kalonian Hydra"
	championName  = "Elspeth, Sun's Champion"
	hydraKill     = "Attack " + championName + " with " + hydraName
)

// eachSoldier applies edit to the first n Soldiers.
func eachSoldier(in aiseat.Input, n int, edit func(*protocol.CardView)) {
	for i := range in.View.Battlefield.Cards {
		if c := &in.View.Battlefield.Cards[i]; c.Name == "Soldier" && n > 0 {
			edit(c)
			n--
		}
	}
}

func TestATramplerKillsAPlaneswalkerPastItsBlockers(t *testing.T) {
	for name, tc := range map[string]struct {
		edit func(aiseat.Input)
		kill bool
	}{
		"as captured": {func(aiseat.Input) {}, true},
		"exactly the loyalty": {func(in aiseat.Input) {
			editCards(t, in, championName, func(c *protocol.CardView) { c.Counters["loyalty"] = 5 })
		}, true},
		"one loyalty more": {func(in aiseat.Input) {
			editCards(t, in, championName, func(c *protocol.CardView) { c.Counters["loyalty"] = 6 })
		}, false},
		"no trample": {func(in aiseat.Input) {
			editCards(t, in, hydraName, func(c *protocol.CardView) { c.Abilities = []string{"haste"} })
		}, false},
		"no attack trigger": {func(in aiseat.Input) {
			editCards(t, in, hydraName, func(c *protocol.CardView) { c.AbilityRows = nil })
		}, false},
		"a first striker with deathtouch": {func(in aiseat.Input) {
			eachSoldier(in, 1, func(c *protocol.CardView) { c.Abilities = []string{"first strike", "deathtouch"} })
		}, false},
		"a first striker that cannot kill it": {func(in aiseat.Input) {
			eachSoldier(in, 1, func(c *protocol.CardView) { c.Abilities = []string{"first strike"} })
		}, true},
	} {
		t.Run(name, func(t *testing.T) {
			in := loadStrengthPosition(t, hydraPosition)
			tc.edit(in)
			p := NewWithConfig(DefaultConfig())
			st := p.newState(in)
			hydra, w := stateCard(t, st, hydraName), stateCard(t, st, championName)
			blockers, _, _ := p.walkerBlockers(st, hydra, w)
			if len(blockers) != 3 {
				t.Fatalf("%d blockers, want the three Soldiers", len(blockers))
			}
			if _, got := p.certainWalkerKill(st, hydra, w, blockers); got != tc.kill {
				t.Errorf("certain kill %v, want %v", got, tc.kill)
			}
			// #9878: short of the kill, the Hydra may still go at Elspeth
			// for the ultimate its excess puts back; that is not the kill.
			if got, why := choseKill(t, in, nil); got != tc.kill {
				t.Errorf("chose the kill %v (%s), want %v", got, why, tc.kill)
			}
			if got, why := choseKill(t, in, func(c *Config) { c.TramplersKillWalkers = false }); got {
				t.Errorf("the kill is chosen with the switch off (%s)", why)
			}
		})
	}
}

// choseKill reports whether the decision is the Hydra's attack at
// Elspeth priced as her kill, and its reason.
func choseKill(t *testing.T, in aiseat.Input, change func(*Config)) (bool, string) {
	t.Helper()
	cfg := DefaultConfig()
	if change != nil {
		change(&cfg)
	}
	d, err := NewWithConfig(cfg).Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	label := in.Moves[d.Index].Label
	return label == hydraKill && strings.Contains(d.Reason, "kills "+championName), label + ": " + d.Reason
}

// stateCard is st's own card with this name.
func stateCard(t *testing.T, st *state, name string) *protocol.CardView {
	t.Helper()
	for _, c := range st.bf {
		if c.Name == name {
			return c
		}
	}
	t.Fatalf("no %s", name)
	return nil
}

// TestACertainWalkerKillCostsTheAttackerItLoses: a deathtouch Soldier
// trades with the Hydra, so the same kill is worth that much less.
func TestACertainWalkerKillCostsTheAttackerItLoses(t *testing.T) {
	value := func(edit func(aiseat.Input)) float64 {
		in := loadStrengthPosition(t, hydraPosition)
		edit(in)
		p := NewWithConfig(DefaultConfig())
		st := p.newState(in)
		v, why, ok := p.walkerAttackValue(st, stateCard(t, st, hydraName), stateCard(t, st, championName))
		if !ok || !strings.Contains(why, "past 3 blocker(s)") {
			t.Fatalf("priced as %q (%v)", why, ok)
		}
		return v
	}
	free := value(func(aiseat.Input) {})
	traded := value(func(in aiseat.Input) {
		eachSoldier(in, 1, func(c *protocol.CardView) { c.Abilities = []string{"deathtouch"} })
	})
	if traded >= free-1 {
		t.Errorf("a kill that loses the Hydra is worth %.2f, a free one %.2f", traded, free)
	}
}

// TestACertainKillStillReadsTheGang: where a block kills the trampler, the
// attack is worth no less than it was as part of a gang, the switch off.
func TestACertainKillStillReadsTheGang(t *testing.T) {
	in := loadStrengthPosition(t, hydraPosition)
	eachSoldier(in, 1, func(c *protocol.CardView) { c.Abilities = []string{"deathtouch"} })
	eachSoldier(in, 3, func(c *protocol.CardView) { c.Tapped = c.Abilities == nil })
	price := func(on bool) (float64, string) {
		cfg := DefaultConfig()
		cfg.TramplersKillWalkers = on
		p := NewWithConfig(cfg)
		st := p.newState(in)
		p.noteAttackOffers(st, in.Moves)
		v, why, _ := p.walkerAttackValue(st, stateCard(t, st, hydraName), stateCard(t, st, championName))
		return v, why
	}
	was, whyWas := price(false)
	now, whyNow := price(true)
	if !strings.Contains(whyWas, "starts a kill") {
		t.Fatalf("switch off: %q (%.2f), want the gang's price", whyWas, was)
	}
	if now < was {
		t.Errorf("%.2f (%s) with the switch, %.2f (%s) without", now, whyNow, was, whyWas)
	}
}

// TestADoomedPlaneswalkerGetsNoSecondAttacker: once the Hydra is declared
// at Elspeth, nothing else is sent at her.
func TestADoomedPlaneswalkerGetsNoSecondAttacker(t *testing.T) {
	in := loadStrengthPosition(t, hydraPosition)
	p := NewWithConfig(DefaultConfig())
	w := stateCard(t, p.newState(in), championName).InstanceID
	editCards(t, in, hydraName, func(c *protocol.CardView) { c.AttackingTarget = w })
	st := p.newState(in)
	if v, why, _ := p.walkerAttackValue(st, stateCard(t, st, "Rose Room Treasurer"), stateCard(t, st, championName)); v != 0 {
		t.Errorf("a second attacker is worth %.2f: %s", v, why)
	}
}
