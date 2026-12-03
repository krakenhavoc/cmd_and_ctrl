package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 GAP7 batch f088 (#6479): Lulu, Vengeful and Wild Hollyphant, the four
// Rasaads and the three Sarevoks. Mind Spike (e4399600-cfa9-40ec-bb68-6ed207631a1d)
// is in this batch's list but was built with batch f085.

const (
	f088LuluVengeful  = "f8e6c53b-6de1-4747-8e32-0bb273b12141"
	f088LuluWild      = "756c1004-e935-4e30-a40a-e74de379143f"
	f088RasaadDragon  = "7ed379b5-a388-45de-ba6c-ea53da42d79c"
	f088RasaadShadow  = "7541dd66-9e3b-41ae-ad79-ba1b850fed26"
	f088RasaadSylvan  = "9fab24cb-98a4-442b-86cf-d3e75cad77fd"
	f088RasaadWarror  = "367cc766-9380-4f02-b626-cf2224f2ed85"
	f088SarevokDeceit = "558584a2-69eb-4cb9-b8a5-479a61214b40"
	f088SarevokDivine = "aeb9376f-aa8a-4ac4-ac44-3c78ba53da36"
	f088SarevokFeroc  = "62aedf66-1fac-450c-a05e-01015543458e"
)

func TestF088EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f088LuluVengeful:  "Lulu, Vengeful Hollyphant",
		f088LuluWild:      "Lulu, Wild Hollyphant",
		f088RasaadDragon:  "Rasaad, Dragon Monk",
		f088RasaadShadow:  "Rasaad, Shadow Monk",
		f088RasaadSylvan:  "Rasaad, Sylvan Monk",
		f088RasaadWarror:  "Rasaad, Warrior Monk",
		f088SarevokDeceit: "Sarevok, Deceitful Usurper",
		f088SarevokDivine: "Sarevok, Divine Usurper",
		f088SarevokFeroc:  "Sarevok, Ferocious Usurper",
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
}

func TestF088PrintedKeywords(t *testing.T) {
	for _, c := range []struct {
		name, oracle string
		keywords     []string
	}{
		{"Lulu, Vengeful Hollyphant", f088LuluVengeful, []string{"flying"}},
		{"Lulu, Wild Hollyphant", f088LuluWild, []string{"flying"}},
		{"Sarevok, Divine Usurper", f088SarevokDivine, []string{"first strike"}},
		{"Sarevok, Ferocious Usurper", f088SarevokFeroc, []string{"menace"}},
	} {
		g := effectstest.NewCatalogGame(t)
		id := effectstest.B12Push(g, g.Seats[0].ID, c.name, "Legendary Creature — Test", c.oracle, 4, 4)
		effectstest.AssertKeywords(t, g, id, c.keywords...)
	}
}

func TestF088VengefulLuluDrainsForEachOtherFlyer(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	life := me.Life
	before := effectstest.LifeOfOpponents(g)
	f088AttackWithFlyers(t, g, f088LuluVengeful, "Lulu, Vengeful Hollyphant", 3)
	effectstest.PassPriorityAroundTable(t, g)
	for i, l := range effectstest.LifeOfOpponents(g) {
		if l != before[i]-3 {
			t.Errorf("opponent %d life %d, want %d", i, l, before[i]-3)
		}
	}
	if me.Life != life+3 {
		t.Errorf("life %d, want %d", me.Life, life+3)
	}
}

func TestF088WildLuluPumpsThoseFlyersOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	lulu, flyers := f088AttackWithFlyers(t, g, f088LuluWild, "Lulu, Wild Hollyphant", 2)
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range flyers {
		if p, tough := effectstest.EffectivePTOf(t, g, id); p != 3 || tough != 3 {
			t.Errorf("a flyer is %d/%d, want 3/3", p, tough)
		}
	}
	if p, tough := effectstest.EffectivePTOf(t, g, lulu); p != 2 || tough != 4 {
		t.Errorf("Lulu is %d/%d, want 2/4: she is not one of the other creatures", p, tough)
	}
	var ground uuid.UUID
	g.ReadSnapshot(func() {
		for _, c := range g.BattlefieldCardsForEffect() {
			if c.Name == "Ground Bear" {
				ground = c.InstanceID
			}
		}
	})
	if p, tough := effectstest.EffectivePTOf(t, g, ground); p != 2 || tough != 2 {
		t.Errorf("the ground creature is %d/%d, want 2/2", p, tough)
	}
}

func f088Kill(t *testing.T, g *game.Game, oracle, name, typeLine string) {
	t.Helper()
	me := g.Seats[0]
	rasaad := effectstest.B12Push(g, me.ID, name, typeLine, oracle, 4, 4)
	effectstest.AdvanceToMain(t, g)
	effectstest.CastCatalogSpell(t, g, "Doom Blade", "Instant", effectstest.DoomBladeOracle,
		[]game.TargetRef{{Kind: game.TargetCard, ID: rasaad}})
	effectstest.PassPriorityAroundTable(t, g)
}

func f088Tokens(g *game.Game, owner uuid.UUID, name string) (n int, power, toughness int, keywords []string) {
	g.ReadSnapshot(func() {
		for _, c := range g.BattlefieldCardsForEffect() {
			if c.Name == name && c.IsToken() && c.Controller == owner {
				n++
				power, toughness = c.Power, c.Toughness
				keywords = c.Keywords
			}
		}
	})
	return n, power, toughness, keywords
}

func TestF088RasaadsMakeTheirTokensWhenTheyDie(t *testing.T) {
	for _, c := range []struct {
		oracle, name, token string
		count, power, tough int
	}{
		{f088RasaadWarror, "Rasaad, Warrior Monk", "Soldier", 3, 1, 1},
		{f088RasaadShadow, "Rasaad, Shadow Monk", "Skeleton", 1, 4, 1},
		{f088RasaadDragon, "Rasaad, Dragon Monk", "Faerie Dragon", 2, 1, 1},
		{f088RasaadSylvan, "Rasaad, Sylvan Monk", "Boar", 2, 2, 2},
	} {
		g := effectstest.NewCatalogGame(t)
		f088Kill(t, g, c.oracle, c.name, "Legendary Creature — Human Monk")
		n, p, tough, kws := f088Tokens(g, g.Seats[0].ID, c.token)
		if n != c.count || p != c.power || tough != c.tough {
			t.Errorf("%s: %d %s tokens of %d/%d, want %d of %d/%d", c.name, n, c.token, p, tough, c.count, c.power, c.tough)
		}
		if c.token == "Skeleton" && !hasString(kws, "menace") {
			t.Errorf("the Skeleton has %v, want menace", kws)
		}
		if c.token == "Faerie Dragon" && !hasString(kws, "flying") {
			t.Errorf("the Faerie Dragons have %v, want flying", kws)
		}
	}
}

func hasString(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}

func f088Sarevok(t *testing.T, oracle, name string, yard ...string) (*game.Game, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	sarevok := effectstest.B12Push(g, me.ID, name, "Legendary Creature — Human Knight", oracle, 4, 4)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	for _, tl := range yard {
		me.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Card " + tl, TypeLine: tl, Owner: me.ID, Controller: me.ID})
	}
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	if effectstest.LatestPickTarget(g, me.ID) != nil {
		effectstest.PickTriggerTarget(t, g, me.ID, bear)
	}
	effectstest.PassPriorityAroundTable(t, g)
	return g, sarevok, bear
}

func TestF088DivineSarevokGivesFirstStrikeAndPowerPerCreatureCard(t *testing.T) {
	g, _, bear := f088Sarevok(t, f088SarevokDivine, "Sarevok, Divine Usurper", "Creature — Elf", "Creature — Orc", "Instant", "Sorcery")
	if p, tough := effectstest.EffectivePTOf(t, g, bear); p != 4 || tough != 2 {
		t.Errorf("Bear is %d/%d, want 4/2 (two creature cards)", p, tough)
	}
	if !effectstest.HasEffectiveKeyword(t, g, bear, "first strike") {
		t.Error("Bear did not gain first strike")
	}
}

func TestF088FerociousSarevokGivesMenace(t *testing.T) {
	g, _, bear := f088Sarevok(t, f088SarevokFeroc, "Sarevok, Ferocious Usurper", "Creature — Elf")
	if p := effectstest.EffectivePower(t, g, bear); p != 3 {
		t.Errorf("Bear has power %d, want 3", p)
	}
	if !effectstest.HasEffectiveKeyword(t, g, bear, "menace") {
		t.Error("Bear did not gain menace")
	}
}

func TestF088DeceitfulSarevokCountsCreaturesInstantsAndSorceries(t *testing.T) {
	g, _, bear := f088Sarevok(t, f088SarevokDeceit, "Sarevok, Deceitful Usurper", "Creature — Elf", "Instant", "Sorcery", "Artifact", "Land")
	if p, tough := effectstest.EffectivePTOf(t, g, bear); p != 5 || tough != 2 {
		t.Errorf("Bear is %d/%d, want 5/2 (creature, instant and sorcery cards only)", p, tough)
	}
	if effectstest.HasEffectiveKeyword(t, g, bear, "first strike") || effectstest.HasEffectiveKeyword(t, g, bear, "menace") {
		t.Error("the Deceitful Usurper grants no keyword")
	}
}

func f088Flyer(g *game.Game, owner uuid.UUID, name string) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: "Creature — Bird", Power: 1, Toughness: 1,
		Owner: owner, Controller: owner, Keywords: []string{"flying"},
	})
}

// f088AttackWithFlyers puts a Lulu on the battlefield, attacks with `n` flyers
// and a ground creature and the Lulu itself, and settles the trigger.
func f088AttackWithFlyers(t *testing.T, g *game.Game, oracle, name string, n int) (lulu uuid.UUID, flyers []uuid.UUID) {
	t.Helper()
	me := g.Seats[0]
	lulu = effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: "Legendary Creature — Elephant Angel", OracleID: oracle,
		Power: 2, Toughness: 4, Owner: me.ID, Controller: me.ID, Keywords: []string{"flying"},
	})
	for i := 0; i < n; i++ {
		flyers = append(flyers, f088Flyer(g, me.ID, "Flyer"))
	}
	ground := effectstest.B12Creature(g, me.ID, "Ground Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	for _, id := range append([]uuid.UUID{lulu, ground}, flyers...) {
		if err := g.DeclareAttacker(id, g.Seats[1].ID); err != nil {
			t.Fatalf("DeclareAttacker: %v", err)
		}
	}
	effectstest.LockInAttacks(t, g)
	return lulu, flyers
}
