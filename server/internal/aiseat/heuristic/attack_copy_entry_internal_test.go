package heuristic

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_copy_entry_internal_test.go is Config.AttackCopyEntry (#8699) on
// judged74's judged-ea0a9fdb-1166-s2: Satya at home at 9 life, a Pyrogoyf
// 5/6 attacking, and no opponent with two untapped creatures for her
// menace.
const satyaEntryWindow = "judged-ea0a9fdb-1166-s2"

func TestSatyaAttacksForTheCopysEntryDamage(t *testing.T) {
	in := loadStrengthPosition(t, satyaEntryWindow)
	if got := decidedLabel(t, DefaultConfig(), in); !strings.HasPrefix(got, "Attack ") || !strings.HasSuffix(got, " with Satya, Aetherflux Genius") {
		t.Errorf("on: chose %q, want Satya's attack", got)
	}
	off := DefaultConfig()
	off.AttackCopyEntry = false
	if got := decidedLabel(t, off, in); strings.HasSuffix(got, "with Satya, Aetherflux Genius") {
		t.Errorf("off: chose %q too; the test no longer shows the switch", got)
	}
	if BaselineConfig().AttackCopyEntry {
		t.Error("AttackCopyEntry is on in BaselineConfig")
	}
}

// The copy of Pyrogoyf sets off two rows: its own, and the original's for
// another Lhurgoyf. Each fact of the board takes one away.
func TestCopyEntryFiringsCountTheRowsTheCopySetsOff(t *testing.T) {
	setRow := func(c *protocol.CardView, e *protocol.EntryPowerDamageView) {
		for i := range c.AbilityRows {
			if p := c.AbilityRows[i].Purpose; p != nil && p.EntryPowerDamage != nil {
				q := *p
				q.EntryPowerDamage = e
				c.AbilityRows[i].Purpose = &q
			}
		}
	}
	for _, tc := range []struct {
		name string
		edit func(c *protocol.CardView)
		want int
	}{
		{"as it was", func(*protocol.CardView) {}, 2},
		{"not a Lhurgoyf: the copy's own row only", func(c *protocol.CardView) { c.TypeLine = "Creature — Beast" }, 1},
		{"only another creature fires it", func(c *protocol.CardView) {
			setRow(c, &protocol.EntryPowerDamageView{Subtype: "lhurgoyf", Others: true})
		}, 1},
		{"nothing deals damage", func(c *protocol.CardView) { setRow(c, nil) }, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := loadStrengthPosition(t, satyaEntryWindow)
			goyf := windowCard(t, in, "Pyrogoyf")
			tc.edit(goyf)
			p := NewWithConfig(DefaultConfig())
			st := p.newState(in)
			if got := st.copyEntryFirings(st.bf[goyf.InstanceID]); got != tc.want {
				t.Errorf("firings = %d, want %d", got, tc.want)
			}
		})
	}
}

// Guard: with no creature to copy whose entry deals damage, Satya keeps
// the reserve as before, and her attack trigger adds nothing.
func TestCopyEntryNeedsACopyThatDealsDamage(t *testing.T) {
	in := loadStrengthPosition(t, satyaEntryWindow)
	goyf := windowCard(t, in, "Pyrogoyf")
	goyf.IsToken = true // Satya copies a nontoken creature only
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	if v := p.copyEntryValue(st, st.bf[windowCard(t, in, "Satya, Aetherflux Genius").InstanceID]); v != 0 {
		t.Errorf("copyEntryValue = %.2f with no nontoken Pyrogoyf, want 0", v)
	}
	if got := decidedLabel(t, DefaultConfig(), in); strings.HasSuffix(got, "with Satya, Aetherflux Genius") {
		t.Errorf("chose %q with nothing for the copy to deal", got)
	}
}
