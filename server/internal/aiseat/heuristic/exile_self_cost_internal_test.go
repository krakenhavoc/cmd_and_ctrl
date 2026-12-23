package heuristic

import (
	"context"
	"strings"
	"testing"
)

// TestEnhancedSurveillanceIsKept pins judged44's judged-c371cfdd-1103-s2
// (seed 7501605, round 6, mkc-revenant-recon, #7458): with
// Config.ChargeExileSelf the bot does not exile Enhanced Surveillance to
// shuffle two lands and Pile On into an 82-card library; off, it does, at
// the flat +0.50 with the enchantment free.
func TestEnhancedSurveillanceIsKept(t *testing.T) {
	in := loadStrengthPosition(t, "judged-c371cfdd-1103-s2")
	pick := func(cfg Config) string {
		d, err := NewWithConfig(cfg).Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		return in.Moves[d.Index].Label
	}
	const exile = "Enhanced Surveillance: Exile this enchantment"
	if got := pick(DefaultConfig()); strings.HasPrefix(got, exile) {
		t.Errorf("the bot chose %q: the enchantment is worth more than the shuffle", got)
	}
	off := DefaultConfig()
	off.ChargeExileSelf = false
	if got := pick(off); !strings.HasPrefix(got, exile) {
		t.Errorf("switch off: the bot chose %q; the test no longer shows the difference", got)
	}
}

// exileSelfCharged reads only a row that exiles its own source from the
// battlefield: not a sacrifice (moves.go's sacrifice rule has it), not a
// card in a graveyard (scavenge, embalm), not a noncreature source whose
// only job is the row, and not with the switch off.
func TestExileSelfChargedReadsOnlyABattlefieldSource(t *testing.T) {
	in := loadStrengthPosition(t, "judged-c371cfdd-1103-s2")
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	var src = st.bf[""]
	for _, c := range st.bf {
		if c.Name == "Enhanced Surveillance" {
			src = c
		}
	}
	if src == nil {
		t.Fatal("no Enhanced Surveillance on the battlefield")
	}
	row := &src.ActivatedAbilities[0]
	if !p.exileSelfCharged(st, src, row) {
		t.Errorf("Enhanced Surveillance's row is not charged")
	}
	sac := *row
	sac.SacrificeSelf = true
	if p.exileSelfCharged(st, src, &sac) {
		t.Errorf("a row that also sacrifices its source is charged twice")
	}
	bare := *src
	bare.AbilityRows = nil
	if p.exileSelfCharged(st, &bare, row) {
		t.Errorf("a noncreature source with no static ability (Hourglass of the Lost's shape) is charged: its row is its job")
	}
	gy := *src
	gy.InstanceID = "not-on-the-battlefield"
	if p.exileSelfCharged(st, &gy, row) {
		t.Errorf("a card off the battlefield is charged")
	}
	off := DefaultConfig()
	off.ChargeExileSelf = false
	if NewWithConfig(off).exileSelfCharged(st, src, row) {
		t.Errorf("switch off: the row is charged")
	}
}
