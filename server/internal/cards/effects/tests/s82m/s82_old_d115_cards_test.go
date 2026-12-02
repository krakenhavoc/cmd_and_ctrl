package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d115_cards_test.go — Champions of Kamigawa, S82 OLD gap batch d115
// (#5603), played through the real catalog entries.

const (
	d115NoDachi   = "417312f8-16ca-47a7-b991-906788691700"
	d115Numai     = "0319a50f-cbcd-45ab-9630-9e9f1498d23d"
	d115Oathkeep  = "7d58b478-a64b-46e9-b62a-08c6c1ca7c13"
	d115OniPoss   = "df059974-2cf4-471e-a1e6-17d053113062"
	d115Kumo      = "a2b29ae0-feaf-4662-9aee-8c6179f91853"
	d115Bell      = "0e3099ca-ac2b-4163-bef7-e62a84567744"
	d115OreGorger = "e5a9d34b-c7d4-4682-8e26-dd82e38ee84e"
	d115Orochi    = "6119fe8e-e7e2-4cc1-a44d-fe95a230db80"
	d115Journey   = "4a080242-412d-4968-ad57-2667dab977f5"
	d115PainKami  = "7d972a9b-86c4-4538-868b-4c64f0c80b1a"
)

func TestD115EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d115NoDachi: "No-Dachi", d115Numai: "Numai Outcast", d115Oathkeep: "Oathkeeper, Takeno's Daisho",
		d115OniPoss: "Oni Possession", d115Kumo: "Orbweaver Kumo", d115Bell: "Order of the Sacred Bell",
		d115OreGorger: "Ore Gorger", d115Orochi: "Orochi Ranger", d115Journey: "Otherworldly Journey",
		d115PainKami: "Pain Kami",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
	if spec, _ := effects.Lookup(d115Orochi); len(spec.Triggered) != 1 {
		t.Errorf("Orochi Ranger has %d triggers, want its one", len(spec.Triggered))
	}
}

func TestD115NoDachiGivesPlusTwoAndFirstStrike(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	host := effectstest.B12Creature(g, me.ID, "Host", "Creature — Bear", 2, 2)
	eq := effectstest.B12Push(g, me.ID, "No-Dachi", "Artifact — Equipment", d115NoDachi, 0, 0)
	if effectstest.HasKeywordOnBattlefield(t, g, host, "first strike") {
		t.Error("first strike before equipping")
	}
	effectstest.EquipTo(t, g, me.ID, eq, host)
	if p, tough := effectstest.EffectivePTOf(t, g, host); p != 4 || tough != 2 {
		t.Errorf("equipped creature is %d/%d, want 4/2", p, tough)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, host, "first strike") {
		t.Error("the equipped creature has no first strike")
	}
}

func TestD115NumaiOutcastPaysFiveLifeToRegenerate(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	id := effectstest.B12Push(g, me.ID, "Numai Outcast", "Creature — Human Samurai", d115Numai, 1, 1)
	effectstest.FloatForTest(g, me, "B")
	before := effectstest.LifeOf(g, me.ID)
	if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if got := effectstest.LifeOf(g, me.ID); got != before-5 {
		t.Errorf("life %d, want %d", got, before-5)
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() { me.Life = 4 })
	effectstest.FloatForTest(g, me, "B")
	if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("activated while unable to pay 5 life")
	}
}

func TestD115OathkeeperReturnsADeadSamuraiAndOnlyASamurai(t *testing.T) {
	for _, c := range []struct {
		typeLine string
		back     bool
	}{{"Creature — Human Samurai", true}, {"Creature — Bear", false}} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		host := effectstest.B12Creature(g, me.ID, "Host", c.typeLine, 2, 2)
		effectstest.SomB1Equip(t, g, me.ID, "Oathkeeper, Takeno's Daisho", d115Oathkeep, host)
		if p, tough := effectstest.EffectivePTOf(t, g, host); p != 5 || tough != 3 {
			t.Errorf("%s: equipped creature is %d/%d, want 5/3", c.typeLine, p, tough)
		}
		effectstest.KillCreature(t, g, me.ID, host)
		effectstest.PassPriorityAroundTable(t, g)
		if got := effectstest.ZoneOf(g, host); (got == game.ZoneBattlefield) != c.back {
			t.Errorf("%s: dead creature is in %v, back on the battlefield want %v", c.typeLine, got, c.back)
		}
	}
}

func TestD115OathkeeperDyingExilesTheCreatureItEquipped(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	host := effectstest.B12Creature(g, me.ID, "Host", "Creature — Human Samurai", 2, 2)
	eq := effectstest.SomB1Equip(t, g, me.ID, "Oathkeeper, Takeno's Daisho", d115Oathkeep, host)
	effectstest.KillCreature(t, g, me.ID, eq)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.ZoneOf(g, host); got != game.ZoneExile {
		t.Errorf("the equipped creature is in %v, want exile", got)
	}
}

func TestD115OniPossessionPumpsMakesADemonSpiritAndEatsACreatureEachUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	host := effectstest.B12Creature(g, me.ID, "Host", "Creature — Bear", 2, 2)
	snack := effectstest.B12Creature(g, me.ID, "Snack", "Creature — Bear", 1, 1)
	effectstest.Enchant(t, g, "Oni Possession", d115OniPoss, host)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePTOf(t, g, host); p != 5 || tough != 5 {
		t.Errorf("enchanted creature is %d/%d, want 5/5", p, tough)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, host, "trample") {
		t.Error("no trample")
	}
	if c := effectstest.FindBattlefieldCardForTest(g, host); c == nil || !c.HasSubtype("Demon") || !c.HasSubtype("Spirit") || c.HasSubtype("Bear") {
		t.Errorf("enchanted creature's types: %+v, want Demon Spirit and no Bear", c)
	}
	effectstest.BeginUpkeep(t, g, me.ID)
	effectstest.AnswerSacrifice(t, g, me.ID, snack)
	if g.Battlefield.Contains(snack) || !g.Battlefield.Contains(host) {
		t.Error("exactly the chosen creature is sacrificed")
	}
}

func d115Cast(t *testing.T, g *game.Game, name, typeLine, cost string) {
	t.Helper()
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: cost, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
}

func TestD115OrbweaverKumoGainsForestwalkOnASpiritOrArcaneSpell(t *testing.T) {
	for _, c := range []struct {
		typeLine string
		walks    bool
	}{{"Instant — Arcane", true}, {"Creature — Spirit", true}, {"Instant", false}} {
		g := effectstest.NewCatalogGame(t)
		kumo := effectstest.B12Push(g, g.Seats[0].ID, "Orbweaver Kumo", "Creature — Spirit", d115Kumo, 3, 4)
		if !effectstest.HasKeywordOnBattlefield(t, g, kumo, "reach") {
			t.Fatal("no reach")
		}
		d115Cast(t, g, "Spell", c.typeLine, "{U}")
		effectstest.PassPriorityAroundTable(t, g)
		if got := effectstest.HasKeywordOnBattlefield(t, g, kumo, "forestwalk"); got != c.walks {
			t.Errorf("%s: forestwalk %v, want %v", c.typeLine, got, c.walks)
		}
	}
}

func TestD115OreGorgerMayDestroyANonbasicLand(t *testing.T) {
	for _, yes := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.B12Push(g, me.ID, "Ore Gorger", "Creature — Spirit", d115OreGorger, 3, 1)
		nonbasic := effectstest.B12Permanent(g, opp.ID, "Strange Land", "Land")
		basic := effectstest.B12Permanent(g, opp.ID, "Forest", "Basic Land — Forest")
		d115Cast(t, g, "Bear", "Creature — Bear", "{1}")
		if effectstest.LatestPickTarget(g, me.ID) != nil {
			t.Fatal("a Bear spell triggered Ore Gorger")
		}
		effectstest.PassPriorityAroundTable(t, g)
		d115Cast(t, g, "Arcane", "Instant — Arcane", "{R}")
		p := effectstest.LatestPickTarget(g, me.ID)
		if p == nil {
			t.Fatal("no target prompt for an Arcane spell")
		}
		if !effectstest.HasID(p.PickTargetCards, nonbasic) || effectstest.HasID(p.PickTargetCards, basic) {
			t.Fatalf("candidates %v: want the nonbasic land only", p.PickTargetCards)
		}
		effectstest.PickCard(t, g, me.ID, nonbasic)
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, yes)
		effectstest.PassPriorityAroundTable(t, g)
		if gone := !g.Battlefield.Contains(nonbasic); gone != yes {
			t.Errorf("yes=%v: nonbasic land destroyed %v", yes, gone)
		}
	}
}

func TestD115OtherworldlyJourneyReturnsTheCreatureWithACounterAtTheEndStep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Otherworldly Journey", "Instant — Arcane", d115Journey, []game.TargetRef{{Kind: game.TargetCard, ID: bear}})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bear) {
		t.Fatal("the Bear was not exiled")
	}
	effectstest.AdvanceToEndStepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	back := effectstest.SemestersEndCard(t, g, "Bear")
	if back.InstanceID == bear || back.Counters[game.CounterPlusOne] != 1 {
		t.Errorf("returned %v with counters %v, want a new object with one +1/+1 counter", back.InstanceID, back.Counters)
	}
}

func TestD115PainKamiDealsXToATargetCreatureAndIsSacrificed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	kami := effectstest.B12Push(g, me.ID, "Pain Kami", "Creature — Spirit", d115PainKami, 2, 2)
	foe := effectstest.P2Tough(g, opp.ID, "Foe")
	effectstest.FloatForTest(g, me, "RRR")
	if err := g.ActivateCatalogAbility(me.ID, kami, 0, game.ActivateAbilityParams{Strict: true, XValue: 2, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: foe}}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if g.Battlefield.Contains(kami) {
		t.Error("the Kami was not sacrificed as a cost")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.DamageMarkedOn(g, foe); got != 2 {
		t.Errorf("%d damage on the target, want 2", got)
	}
}
