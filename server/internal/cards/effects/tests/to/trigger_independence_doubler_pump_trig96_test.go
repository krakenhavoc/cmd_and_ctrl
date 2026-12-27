package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_doubler_pump_trig96_test.go — a cast trigger that
// pumps its own source asked "Veyran's trigger changes the rules the other
// triggers resolve under" beside any damage trigger, because the source
// carries a trigger doubler (Veyran, Voice of Duality; Harmonic Prodigy's
// prowess). A +1/+1 until end of turn changes only the source's power and
// toughness, and neither doubler reads those, so the pump can't change
// what the doubler does.

const (
	veyranOracleTrig96          = "d57a6b19-bd06-4b07-8ee1-0b45612ba9e4"
	kessigFlamebreatherTrig96   = "eadd9559-6dcb-4b96-8c95-58abddd0e120"
	harmonicProdigyOracleTrig96 = "2e2ace5b-4018-43af-8e72-ebafec1a7739"
	guttersnipeOracleTrig96     = "c6bdaf76-6a03-4695-9c4b-f040e73435af"
	delneyOracleTrig96          = "245d0ccf-87b6-460a-8b99-9e2079f2d375"
	// powerDoublerTrig96 is a probe: a creature with a self-pump
	// magecraft and a doubler that does NOT declare it reads no power
	// or toughness.
	powerDoublerTrig96 = "test-trig96-power-doubler"
)

func doublerPumpTable(t *testing.T) (*game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	return g, me
}

// Veyran's doubled pump beside Kessig Flamebreather's doubled ping: four
// items, no prompt, and all four resolve.
func TestVeyranPumpBesideAPingDoesNotAsk(t *testing.T) {
	g, me := doublerPumpTable(t)
	veyran := effectstest.PushCatalogPermanent(g, me.ID, "Veyran, Voice of Duality", "Legendary Creature — Efreet Wizard", veyranOracleTrig96, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Kessig Flamebreather", "Creature — Human Shaman", kessigFlamebreatherTrig96, false)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	life := opp.Life
	before := effectstest.EffectivePower(t, g, veyran)
	effectstest.CastNoncreature(t, g)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.EffectivePower(t, g, veyran) - before; got != 2 {
		t.Errorf("Veyran grew by %d, want 2 (its magecraft, doubled)", got)
	}
	if got := life - opp.Life; got != 2 {
		t.Errorf("the opponent lost %d, want 2 (Kessig's ping, doubled)", got)
	}
}

// Harmonic Prodigy's own prowess beside Guttersnipe's ping, which the
// Prodigy doubles (a Shaman): no prompt.
func TestHarmonicProdigyProwessBesideAPingDoesNotAsk(t *testing.T) {
	g, me := doublerPumpTable(t)
	prodigy := effectstest.PushCatalogPermanent(g, me.ID, "Harmonic Prodigy", "Creature — Human Wizard", harmonicProdigyOracleTrig96, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Guttersnipe", "Creature — Goblin Shaman", guttersnipeOracleTrig96, false)
	before := effectstest.EffectivePower(t, g, prodigy)
	effectstest.CastNoncreature(t, g)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.EffectivePower(t, g, prodigy) - before; got != 1 {
		t.Errorf("the Prodigy grew by %d, want 1", got)
	}
}

// A doubler that doesn't declare it reads no power or toughness keeps the
// prompt: its Applies could read the pumped creature's power (Delney,
// Streetwise Lookout reads a source's).
func TestUndeclaredDoublerPumpStillAsks(t *testing.T) {
	effectstest.RegisterForTest(t, effects.Spec{
		OracleID: powerDoublerTrig96, Name: "Power Doubler Probe",
		Triggered: []game.TriggeredAbility{
			effects.Magecraft("Power Doubler Probe — gets +1/+1 until end of turn",
				effects.ThisGetsUntilEndOfTurn(1, 1, "Power Doubler Probe — pump")),
		},
		TriggerDoublers: []game.TriggerDoubler{{
			Label:   "Power Doubler Probe",
			Applies: func(*game.Game, game.TriggerDoublingQuery) bool { return false },
		}},
	})
	g, me := doublerPumpTable(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Power Doubler Probe", "Creature — Human Wizard", powerDoublerTrig96, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Kessig Flamebreather", "Creature — Human Shaman", kessigFlamebreatherTrig96, false)
	before := promptsByReason(t, game.TriggerOrderReasonRules)
	effectstest.CastNoncreature(t, g)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Fatal("no prompt, want one")
	}
	if got := promptsByReason(t, game.TriggerOrderReasonRules) - before; got != 1 {
		t.Errorf("counted %v under rules, want 1", got)
	}
}

// Veyran declares that its doubler reads no power or toughness, and Delney,
// Streetwise Lookout, whose doubler reads a source's power, doesn't.
func TestDoublerPowerToughnessDeclarations(t *testing.T) {
	for _, c := range []struct {
		oracle string
		want   bool
	}{
		{veyranOracleTrig96, true},
		{harmonicProdigyOracleTrig96, true},
		{delneyOracleTrig96, false},
	} {
		spec, ok := effects.Lookup(c.oracle)
		if !ok || len(spec.TriggerDoublers) != 1 {
			t.Fatalf("%s: %+v", c.oracle, spec.TriggerDoublers)
		}
		if got := spec.TriggerDoublers[0].ReadsNoPowerToughness; got != c.want {
			t.Errorf("%s: ReadsNoPowerToughness %v, want %v", spec.Name, got, c.want)
		}
	}
}
