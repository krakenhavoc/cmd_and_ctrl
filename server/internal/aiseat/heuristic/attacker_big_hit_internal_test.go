package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attacker_big_hit_internal_test.go pins Config.AttackerRemovalBigHit
// (#10348) on judged158's window: seed 15840000 (table F4,
// m3c-eldrazi-incursion, m3c-tricky-terrain, lcc-explorers-of-the-deep,
// dsc-jump-scare, game 1), round 12, declare attackers, seq 2093. The
// bot is on 18 with Ulalek (2/5) untapped; Worldspine Wurm (15/15
// trample), Experiment Twelve (8/8) and a face-down 2/2 attack it.

const (
	beastAtWurm   = "Cast Beast Within targeting Worldspine Wurm"
	beastAtTwelve = "Cast Beast Within targeting Experiment Twelve"
)

func bigHitOff() Config {
	c := DefaultConfig()
	c.AttackerRemovalBigHit = false
	return c
}

// TestBeastWithinGoesAtTheWurm: after Ulalek's best block 20 is coming
// at 18, with a 6-counter Walking Ballista at home. The Wurm's kill
// leaves 5 + 6 and the bot lives; Experiment Twelve's leaves 12 + 6.
func TestBeastWithinGoesAtTheWurm(t *testing.T) {
	in := loadWindow(t, "10348-beast-within-at-wurm")
	if got := decideLabel(t, bigHitOff(), in); got != beastAtTwelve {
		t.Fatalf("switch off: chose %q, want %q as develop did; the test no longer shows the difference", got, beastAtTwelve)
	}
	if got := decideLabel(t, DefaultConfig(), in); got != beastAtWurm {
		t.Errorf("chose %q, want %q", got, beastAtWurm)
	}
}

// TestBestBlockedDamageOnTheWurmWindow: Experiment Twelve tramples too,
// so Ulalek's block stops 5 of either.
func TestBestBlockedDamageOnTheWurmWindow(t *testing.T) {
	in := loadWindow(t, "10348-beast-within-at-wurm")
	st := NewWithConfig(DefaultConfig()).newState(in)
	wurm := cardNamed(t, st, "Worldspine Wurm")
	twelve := cardNamed(t, st, "Experiment Twelve")
	for _, c := range []struct {
		name string
		skip map[string]bool
		want int
	}{
		{"all three", nil, 20},
		{"without the Wurm", map[string]bool{wurm.InstanceID: true}, 5},
		{"without Experiment Twelve", map[string]bool{twelve.InstanceID: true}, 12},
	} {
		if got := st.bestBlockedDamage(c.skip); got != c.want {
			t.Errorf("%s: %d through, want %d", c.name, got, c.want)
		}
	}
}

// TestSmallHitKeepsTheOldRule: on 40 life the Wurm's 15 is under 40% of
// it, so neither kill is credited and the pick is develop's.
func TestSmallHitKeepsTheOldRule(t *testing.T) {
	in := withMyLife(loadWindow(t, "10348-beast-within-at-wurm"), 40)
	on, off := decideLabel(t, DefaultConfig(), in), decideLabel(t, bigHitOff(), in)
	if on != off {
		t.Errorf("on 40 life chose %q, want the switch-off pick %q", on, off)
	}
}

// TestLethalHitIsCreditedAsASave: on 18 life the Wurm's kill is a save
// (credited above shieldLethalSave) and Experiment Twelve's leaves the
// bot inside the Ballista's reach (nothing); on 4 life the bot dies to
// what is left either way and nothing is credited.
func TestLethalHitIsCreditedAsASave(t *testing.T) {
	credit := func(life int, name string) float64 {
		in := withMyLife(loadWindow(t, "10348-beast-within-at-wurm"), life)
		p := NewWithConfig(DefaultConfig())
		st := p.newState(in)
		id := cardNamed(t, st, name).InstanceID
		return p.attackerBigHitSave(st, []targetRef{{Kind: "card", ID: id}}, func(targetRef) *protocol.TargetPurposeView { return nil }, nil)
	}
	if got := credit(18, "Worldspine Wurm"); got <= shieldLethalSave {
		t.Errorf("on 18: Wurm credit %.2f, want above %.2f", got, shieldLethalSave)
	}
	if got := credit(18, "Experiment Twelve"); got != 0 {
		t.Errorf("on 18: Experiment Twelve credit %.2f, want 0 (12 + 6 pings still kill)", got)
	}
	if got := credit(4, "Worldspine Wurm"); got != 0 {
		t.Errorf("on 4 life: credit %.2f, want 0", got)
	}
}

// TestBigHitShortOfLethalIsCredited: on 30 life nothing is lethal (20 +
// 6 pings), but the Wurm's 15 is half of it: credited the curve's price,
// under shieldLethalSave. Experiment Twelve's 8 is under 40% of 30.
func TestBigHitShortOfLethalIsCredited(t *testing.T) {
	in := withMyLife(loadWindow(t, "10348-beast-within-at-wurm"), 30)
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	none := func(targetRef) *protocol.TargetPurposeView { return nil }
	at := func(name string) []targetRef {
		return []targetRef{{Kind: "card", ID: cardNamed(t, st, name).InstanceID}}
	}
	if got := p.attackerBigHitSave(st, at("Worldspine Wurm"), none, nil); got <= 0 || got >= shieldLethalSave {
		t.Errorf("Wurm credit %.2f, want in (0, %.2f)", got, shieldLethalSave)
	}
	if got := p.attackerBigHitSave(st, at("Experiment Twelve"), none, nil); got != 0 {
		t.Errorf("Experiment Twelve credit %.2f, want 0", got)
	}
}
