package testsst

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// steamflogger_boss_test.go — Steamflogger Boss (#5594): other Riggers you
// control get +1/+0 and have haste; nothing else does.

const steamfloggerBossOracle = "4d614c79-7934-4662-9ce1-22b57d5137f7"

func TestSteamfloggerBossIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(steamfloggerBossOracle)
	if !ok {
		t.Fatal("Steamflogger Boss is not in the catalog")
	}
	if spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("completeness %v with %d caveats, want Full with none", spec.Completeness, len(spec.Caveats))
	}
}

func TestSteamfloggerBossPumpsAndHastesOtherRiggersYouControl(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	boss := effectstest.B12Push(g, me.ID, "Steamflogger Boss", "Creature — Goblin Rigger", steamfloggerBossOracle, 3, 3)
	rigger := effectstest.B12Creature(g, me.ID, "Steamflogger Temp", "Creature — Goblin Rigger", 1, 1)
	goblin := effectstest.B12Creature(g, me.ID, "Plain Goblin", "Creature — Goblin", 1, 1)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Rigger", "Creature — Goblin Rigger", 1, 1)
	changeling := effectstest.Pr7bCreature(g, me.ID, "Changeling Test", 1, "{1}", nil, "changeling")

	cases := []struct {
		name  string
		got   func() (int, bool)
		power int
		haste bool
	}{
		{"the other Rigger", func() (int, bool) {
			return effectstest.EffectivePower(t, g, rigger), effectstest.HasEffectiveKeyword(t, g, rigger, "haste")
		}, 2, true},
		{"a changeling", func() (int, bool) {
			return effectstest.EffectivePower(t, g, changeling), effectstest.HasEffectiveKeyword(t, g, changeling, "haste")
		}, 2, true},
		{"the Boss itself", func() (int, bool) {
			return effectstest.EffectivePower(t, g, boss), effectstest.HasEffectiveKeyword(t, g, boss, "haste")
		}, 3, false},
		{"a non-Rigger Goblin", func() (int, bool) {
			return effectstest.EffectivePower(t, g, goblin), effectstest.HasEffectiveKeyword(t, g, goblin, "haste")
		}, 1, false},
		{"an opponent's Rigger", func() (int, bool) {
			return effectstest.EffectivePower(t, g, theirs), effectstest.HasEffectiveKeyword(t, g, theirs, "haste")
		}, 1, false},
	}
	for _, tc := range cases {
		p, h := tc.got()
		if p != tc.power || h != tc.haste {
			t.Errorf("%s: power %d, haste %v; want %d, %v", tc.name, p, h, tc.power, tc.haste)
		}
	}
}
