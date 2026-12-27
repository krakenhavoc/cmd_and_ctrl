package testsp

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Proper Laboratory Attire (S82 gap8 g024, seam S8-12): +2/+1 and protection
// from die rolls, judged by the source's oracle text.

const properLabAttireOracle = "073678c4-bde9-4e7e-84ec-5284092d1d40"

func TestProperLaboratoryAttireIsFull(t *testing.T) {
	spec, ok := effects.Lookup(properLabAttireOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec = %+v", spec)
	}
}

func TestProperLaboratoryAttireStopsDieRollersOnly(t *testing.T) {
	const roller, plain = "roller-oracle", "plain-oracle"
	effectstest.InstallOracleFacts(t, effectstest.FakeOracleFacts{
		roller: {Name: "Roller", Text: "{T}: Roll a six-sided die. This creature deals damage equal to the result to any target."},
		plain:  {Name: "Plain", Text: "Flying"},
	})
	for _, tc := range []struct {
		oracle    string
		protected bool
	}{{roller, true}, {plain, false}, {"", false}} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
		bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
		attire := effectstest.PushCatalogPermanent(g, me.ID, "Proper Laboratory Attire", effectstest.EquipTypeLine, properLabAttireOracle, false)
		effectstest.EquipTo(t, g, me.ID, attire, bear)
		c := effectstest.LayeredCard(t, g, bear)
		if c.Effective().Power != 4 || c.Effective().Toughness != 3 {
			t.Fatalf("equipped bear is %d/%d, want 4/3", c.Effective().Power, c.Effective().Toughness)
		}
		if !effectstest.HasKeywordOnBattlefield(t, g, bear, "protection from die rolls") {
			t.Fatal("no protection from die rolls")
		}
		src := effectstest.B12Creature(g, opp.ID, "Source", "Creature — Goblin", 2, 2)
		g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, src).OracleID = tc.oracle })
		g.BumpLayerVersionForTest()
		effectstest.Pr6Damage(t, g, src, bear, 1)
		if dealt := effectstest.Pr6Marked(g, bear) > 0; dealt == tc.protected {
			t.Errorf("source %q: damage dealt=%v, protected=%v", tc.oracle, dealt, tc.protected)
		}
		// The protection is a characteristic match: a roller can't target,
		// block or attach to the creature either (CR 702.16b-e).
		srcCard := effectstest.FindBattlefieldCardForTest(g, src)
		host := effectstest.LayeredCard(t, g, bear)
		prot := game.ProtectedFrom(nil, &host, game.SourceCharacteristics(srcCard))
		if prot != tc.protected {
			t.Errorf("source %q: HasProtectionFrom = %v, want %v", tc.oracle, prot, tc.protected)
		}
	}
}
