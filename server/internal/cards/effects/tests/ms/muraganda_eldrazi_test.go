package testsms

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// muraganda_eldrazi_test.go — Muraganda Eldrazi (Mystery Booster 2
// playtest, S82 GAP8b, #6479): devoid, deworded, and the cast trigger's
// primeval counter, driven through the engine.

const (
	mb2MuragandaEldrazi = "e73e2f8a-44d8-4fc3-afa9-3eec2d61d88c"
	mb2Petroglyphs      = "e6eff050-f1f6-49ce-a92e-1d1e13e51084"
	mb2BatteryBearer    = "de6fd93e-16d8-4855-a655-1cc0755c5d15"
)

func TestMB2MuragandaEldraziIsFull(t *testing.T) {
	spec, ok := effects.Lookup(mb2MuragandaEldrazi)
	if !ok || spec.Name != "Muraganda Eldrazi" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec %+v", spec)
	}
}

func mb2EldraziTable(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	return g, g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

func mb2EldraziCard(owner uuid.UUID) game.Card {
	return game.Card{InstanceID: uuid.New(), Name: "Muraganda Eldrazi", TypeLine: "Creature — Eldrazi Dinosaur",
		OracleID: mb2MuragandaEldrazi, ManaCost: "{4}{W}", Power: 6, Toughness: 5, Owner: owner, Controller: owner}
}

func mb2Card(t *testing.T, g *game.Game, id uuid.UUID) game.Card {
	t.Helper()
	var out game.Card
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c := effectstest.FindBattlefieldCardForTest(g, id)
		if c == nil {
			t.Fatalf("%v is not on the battlefield", id)
		}
		out = *c
	})
	return out
}

func mb2AddCounter(t *testing.T, g *game.Game, id uuid.UUID, kind string) {
	t.Helper()
	var err error
	g.WithWriteLock(func() { err = g.AddCounterForEffect(id, kind, 1) })
	if err != nil {
		t.Fatalf("add %s counter: %v", kind, err)
	}
}

// The cast trigger puts the counter on before the spell resolves, and the
// creature loses flying; the Eldrazi itself is colourless, has both its
// keywords and counts as having no abilities (Petroglyphs pumps it).
func TestMB2MuragandaEldraziCastTriggerAndDeworded(t *testing.T) {
	g, me, opp := mb2EldraziTable(t)
	flyer := effectstest.Pr7bCreature(g, opp.ID, "Flyer", 2, "{1}{U}", []string{"U"}, "flying")
	effectstest.B12Push(g, me.ID, "Muraganda Petroglyphs", "Enchantment", mb2Petroglyphs, 0, 0)
	if p := effectstest.EffectivePower(t, g, flyer); p != 2 {
		t.Fatalf("the flyer is %d power before the counter, want 2", p)
	}

	eldrazi := mb2EldraziCard(me.ID)
	me.Hand.PushTop(eldrazi)
	if err := g.CastSpell(me.ID, eldrazi.InstanceID, game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("cast with an empty pool")
	}
	g.WithWriteLock(func() { me.ManaPool.AddMana(effectstest.ManaTokens("W", "C", "C", "C", "C")...) })
	if err := g.CastSpell(me.ID, eldrazi.InstanceID, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PickCard(t, g, me.ID, flyer)
	// Resolve only the trigger: the spell is still on the stack under it.
	effectstest.ResolveTopOfStack(t, g)
	if f := mb2Card(t, g, flyer); f.Counters[game.CounterPrimeval] != 1 {
		t.Fatalf("flyer counters %v, want one primeval", f.Counters)
	}
	f := mb2Card(t, g, flyer)
	if game.HasKeyword(&f, "flying") || !f.HasNoAbilities() {
		t.Errorf("the primeval creature still has flying (%v) or abilities", f.Effective().Abilities)
	}
	if p := effectstest.EffectivePower(t, g, flyer); p != 4 {
		t.Errorf("the primeval creature is %d power under Petroglyphs, want 4", p)
	}

	effectstest.PassPriorityAroundTable(t, g)
	e := mb2Card(t, g, eldrazi.InstanceID)
	if !e.IsColorless() {
		t.Errorf("Muraganda Eldrazi has colours %v, want colourless (devoid)", e.EffectiveColors())
	}
	if !game.HasKeyword(&e, game.KeywordDevoid) || !game.HasKeyword(&e, game.KeywordDeworded) || !e.HasNoAbilities() {
		t.Errorf("Eldrazi abilities %v, HasNoAbilities %v", e.Effective().Abilities, e.HasNoAbilities())
	}
	if p := effectstest.EffectivePower(t, g, eldrazi.InstanceID); p != 8 {
		t.Errorf("Eldrazi is %d power under Petroglyphs, want 8 (deworded)", p)
	}

	// Deworded still counts it as having none with a keyword on it, and
	// that keyword still works.
	mb2AddCounter(t, g, eldrazi.InstanceID, game.CounterFlying)
	e = mb2Card(t, g, eldrazi.InstanceID)
	if !game.HasKeyword(&e, "flying") || !e.HasNoAbilities() {
		t.Errorf("deworded with a flying counter: flying %v, no abilities %v", game.HasKeyword(&e, "flying"), e.HasNoAbilities())
	}
	if p := effectstest.EffectivePower(t, g, eldrazi.InstanceID); p != 8 {
		t.Errorf("Eldrazi with flying is %d power under Petroglyphs, want 8", p)
	}
}

// A creature with a primeval counter can't gain abilities: a keyword
// counter and a granted mana ability (Battery Bearer) both stay off it, and
// its own statics stop (a primeval Battery Bearer grants nothing).
func TestMB2PrimevalCounterCantGainAbilities(t *testing.T) {
	g, me, _ := mb2EldraziTable(t)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	bearer := effectstest.B12Push(g, me.ID, "Battery Bearer", "Creature — Human Artificer", mb2BatteryBearer, 3, 4)
	b := mb2Card(t, g, bear)
	if len(game.ManaAbilitiesOf(&b)) != 1 {
		t.Fatalf("the bear has %d mana abilities under Battery Bearer, want 1", len(game.ManaAbilitiesOf(&b)))
	}

	mb2AddCounter(t, g, bear, game.CounterPrimeval)
	mb2AddCounter(t, g, bear, game.CounterTrample)
	b = mb2Card(t, g, bear)
	if n := len(game.ManaAbilitiesOf(&b)); n != 0 {
		t.Errorf("the primeval bear has %d mana abilities, want 0", n)
	}
	if game.HasKeyword(&b, "trample") || !b.HasNoAbilities() {
		t.Errorf("the primeval bear gained trample: %v", b.Effective().Abilities)
	}

	// A primeval Battery Bearer grants nothing to anyone.
	other := effectstest.B12Creature(g, me.ID, "Other Bear", "Creature — Bear", 2, 2)
	mb2AddCounter(t, g, bearer, game.CounterPrimeval)
	o := mb2Card(t, g, other)
	if n := len(game.ManaAbilitiesOf(&o)); n != 0 {
		t.Errorf("a primeval Battery Bearer still grants %d mana abilities", n)
	}
	br := mb2Card(t, g, bearer)
	if n := len(game.ManaAbilitiesOf(&br)); n != 0 {
		t.Errorf("the primeval Battery Bearer has %d mana abilities, want 0", n)
	}
}

// The counter's rule is about a CREATURE: on a noncreature permanent it
// does nothing.
func TestMB2PrimevalCounterOnlyAffectsCreatures(t *testing.T) {
	g, me, _ := mb2EldraziTable(t)
	petro := effectstest.B12Push(g, me.ID, "Muraganda Petroglyphs", "Enchantment", mb2Petroglyphs, 0, 0)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	mb2AddCounter(t, g, petro, game.CounterPrimeval)
	if p := effectstest.EffectivePower(t, g, bear); p != 4 {
		t.Errorf("Petroglyphs with a primeval counter: bear is %d power, want 4", p)
	}
}
