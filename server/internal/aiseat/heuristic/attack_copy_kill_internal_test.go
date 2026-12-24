package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_copy_kill_internal_test.go is Config.AttackCopyKill (#7381) on
// judged42's judged-64736e7c-1923-s1: Satya ready, Pyrogoyf 6/7 tapped,
// heuristic0 on 3 life behind five blockers and heuristic2 on 14.
const satyaWindow = "judged-64736e7c-1923-s1"

func windowCard(t *testing.T, in aiseat.Input, name string) *protocol.CardView {
	t.Helper()
	for i := range in.View.Battlefield.Cards {
		if c := &in.View.Battlefield.Cards[i]; c.Name == name {
			return c
		}
	}
	t.Fatalf("no %s on the battlefield", name)
	return nil
}

func TestSatyaAttacksForTheCopysKill(t *testing.T) {
	const want = "Attack heuristic0 with Satya, Aetherflux Genius"
	in := loadStrengthPosition(t, satyaWindow)
	if got := decidedLabel(t, DefaultConfig(), in); got != want {
		t.Errorf("on: chose %q, want %q", got, want)
	}
	off := DefaultConfig()
	off.AttackCopyKill = false
	if got := decidedLabel(t, off, in); got == want {
		t.Errorf("off: chose %q too; the test no longer shows the switch", got)
	}
	if b := BaselineConfig(); b.AttackCopyKill || b.PriceEntryPowerDamage {
		t.Error("AttackCopyKill or PriceEntryPowerDamage is on in BaselineConfig")
	}
}

// Each change takes the kill away, or keeps it, by one fact of the board.
func TestTheCopysKillNeedsEveryHalf(t *testing.T) {
	row := func(c *protocol.CardView, set func(*protocol.PurposeView)) {
		for i := range c.AbilityRows {
			if p := c.AbilityRows[i].Purpose; p != nil {
				q := *p
				set(&q)
				c.AbilityRows[i].Purpose = &q
			}
		}
	}
	for _, tc := range []struct {
		name string
		edit func(t *testing.T, in aiseat.Input)
		kill bool
	}{
		{"as it was", func(*testing.T, aiseat.Input) {}, true},
		{"exactly lethal", func(_ *testing.T, in aiseat.Input) { in.View.Seats[0].Life = 6 }, true},
		{"one life more than one firing", func(_ *testing.T, in aiseat.Input) { in.View.Seats[0].Life = 7 }, false},
		{"+1/+1 counters are not copied", func(t *testing.T, in aiseat.Input) {
			c := windowCard(t, in, "Pyrogoyf")
			c.Counters = map[string]int{"+1/+1": 4}
		}, false},
		{"a token is no nontoken creature", func(t *testing.T, in aiseat.Input) { windowCard(t, in, "Pyrogoyf").IsToken = true }, false},
		{"a legend's copy is left out", func(t *testing.T, in aiseat.Input) {
			windowCard(t, in, "Pyrogoyf").TypeLine = "Legendary Creature — Lhurgoyf"
		}, false},
		{"the source fires for itself whatever its type", func(t *testing.T, in aiseat.Input) {
			windowCard(t, in, "Pyrogoyf").TypeLine = "Creature — Beast"
		}, true},
		{"only another creature fires it, and the original sees the copy", func(t *testing.T, in aiseat.Input) {
			row(windowCard(t, in, "Pyrogoyf"), func(p *protocol.PurposeView) {
				p.EntryPowerDamage = &protocol.EntryPowerDamageView{Others: true}
			})
		}, true},
		{"nothing deals damage", func(t *testing.T, in aiseat.Input) {
			row(windowCard(t, in, "Pyrogoyf"), func(p *protocol.PurposeView) { p.EntryPowerDamage = nil })
		}, false},
		{"the seat can't lose life", func(_ *testing.T, in aiseat.Input) { in.View.Seats[0].LifeTotalLocked = true }, false},
		{"the seat can't be targeted", func(_ *testing.T, in aiseat.Input) { in.View.Seats[0].Keywords = []string{"hexproof"} }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := loadStrengthPosition(t, satyaWindow)
			tc.edit(t, in)
			got := decidedLabel(t, DefaultConfig(), in)
			if kill := got == "Attack heuristic0 with Satya, Aetherflux Genius"; kill != tc.kill {
				t.Errorf("chose %q, want the copy's kill: %v", got, tc.kill)
			}
		})
	}
}
