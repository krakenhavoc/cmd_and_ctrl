package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// blocker_shield_internal_test.go is #6770's Config.ShieldsMakeBlockers
// (shield_save.go).

// TestArachnogenesisIsHeldAgainstALethalBoard is
// judged-caadad97-3019-s3 (group-hug, seed 157309, round 13): at 2 life,
// facing heuristic0's board and its Treasures for the attack taxes, the
// bot cast Temple Bell (4 mana with Thalia's tax) and left 1 mana, giving
// up Arachnogenesis. With the switch Arachnogenesis is a shield hold card
// and the bot keeps its mana; without it the bot casts Temple Bell.
func TestArachnogenesisIsHeldAgainstALethalBoard(t *testing.T) {
	in := loadStrengthPosition(t, "judged-caadad97-3019-s3")
	if got := decideLabel(t, DefaultConfig(), in); got != "Pass priority" {
		t.Errorf("with ShieldsMakeBlockers the bot chose %q, want Pass priority", got)
	}
	off := DefaultConfig()
	off.ShieldsMakeBlockers = false
	if got := decideLabel(t, off, in); got != "Cast Temple Bell" {
		t.Errorf("without ShieldsMakeBlockers the bot chose %q; the switch is not what holds Arachnogenesis", got)
	}
}

// TestShieldSpellReadsBlockerFogs: prevent with makes_blocker is a shield
// under the switch; a blocker answer alone, one beside another answer,
// a permanent spell and the switch off are not.
func TestShieldSpellReadsBlockerFogs(t *testing.T) {
	spell := func(answers ...string) *protocol.CardView {
		a := append([]string(nil), answers...)
		return &protocol.CardView{TypeLine: "Instant", Purpose: &protocol.PurposeView{Answers: &a}}
	}
	creature := spell("prevent", "makes_blocker")
	creature.TypeLine = "Creature — Frog"
	offCfg := DefaultConfig()
	offCfg.ShieldsMakeBlockers = false
	on, off := NewWithConfig(DefaultConfig()), NewWithConfig(offCfg)
	for _, tc := range []struct {
		name string
		p    *Policy
		c    *protocol.CardView
		want bool
	}{
		{"Arachnogenesis", on, spell("prevent", "makes_blocker"), true},
		{"a plain Fog", on, spell("prevent"), true},
		{"a blocker alone", on, spell("makes_blocker"), false},
		{"a blocker beside a counter", on, spell("prevent", "makes_blocker", "counter"), false},
		{"a creature (Haze Frog)", on, creature, false},
		{"switch off", off, spell("prevent", "makes_blocker"), false},
	} {
		if got := tc.p.shieldSpell(tc.c, castParams{}); got != tc.want {
			t.Errorf("%s: shieldSpell = %v, want %v", tc.name, got, tc.want)
		}
	}
}
