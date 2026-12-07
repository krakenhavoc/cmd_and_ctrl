package testscm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// conspiracy_s82_gap7_f245_test.go — GAP7 batch f245 (cross-mode references, #6479):
// Everyone's an Impostor, The Weekly Princess and Syr Cadian, Knight Owl.

const (
	f245ImpostorOracle = "1b36bed9-ca10-49ef-b63d-513cc7e9ab94"
	f245PrincessOracle = "3088d1ba-a478-4657-8675-195fc4f7d23c"
	f245CadianOracle   = "d847854a-8449-4731-a320-b144995042f4"
)

func TestF245CardsAreRegisteredFull(t *testing.T) {
	for name, oracle := range map[string]string{
		"Everyone's an Impostor": f245ImpostorOracle, "The Weekly Princess": f245PrincessOracle,
		"Syr Cadian, Knight Owl": f245CadianOracle,
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v, name %q, completeness %s, caveats %v", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestF245EveryonesAnImpostorGivesEveryCreatureChangeling(t *testing.T) {
	g, me := consTable(t, consCard("Everyone's an Impostor", f245ImpostorOracle))
	consBegin(t, g)
	mine := effectstest.B12Creature(g, me.ID, "Grizzly Bears", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, g.Seats[1].ID, "Goblin Guide", "Creature — Goblin Scout", 2, 2)
	for _, id := range []uuid.UUID{mine, theirs} {
		if !effectstest.HasEffectiveKeyword(t, g, id, "changeling") {
			t.Errorf("creature %s lacks changeling", id)
		}
		c, ok := effectstest.BattlefieldCard(g, id)
		if !ok || !c.HasSubtype("Elf") || !c.HasSubtype("Goblin") || !c.HasSubtype("Bear") {
			t.Errorf("creature %s is not every creature type", id)
		}
	}
	land := effectstest.PushCatalogPermanent(g, me.ID, "Forest", "Basic Land — Forest", "", false)
	if c, _ := effectstest.BattlefieldCard(g, land); c.HasSubtype("Elf") || effectstest.HasEffectiveKeyword(t, g, land, "changeling") {
		t.Error("a land got changeling")
	}
}

func TestF245EveryonesAnImpostorDoesNothingFromTheSideboardOfNobody(t *testing.T) {
	g, me := consTable(t)
	consBegin(t, g)
	bear := effectstest.B12Creature(g, me.ID, "Grizzly Bears", "Creature — Bear", 2, 2)
	if effectstest.HasEffectiveKeyword(t, g, bear, "changeling") {
		t.Error("changeling with no conspiracy in the game")
	}
}

func f245Flip(g *game.Game) { g.WithWriteLock(func() { g.ToggleDayNightForEffect() }) }

func TestF245WeeklyPrincessCountsNightBecomingDay(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	id := effectstest.CastCatalogSpell(t, g, "The Weekly Princess", "Legendary Creature — Human Noble", f245PrincessOracle, nil)
	effectstest.MonSettle(t, g)
	if !g.IsDay() {
		t.Fatalf("entering from neither: %q, want day", g.DayNightDesignation())
	}
	counters := func() int { c, _ := effectstest.BattlefieldCard(g, id); return c.Counters["+1/+1"] }
	// Day becoming night is not her trigger.
	f245Flip(g)
	effectstest.MonSettle(t, g)
	if counters() != 0 {
		t.Fatalf("counters = %d after day became night, want 0", counters())
	}
	// Night becoming day is.
	f245Flip(g)
	effectstest.MonSettle(t, g)
	if counters() != 1 {
		t.Fatalf("counters = %d after night became day, want 1", counters())
	}
	if opp.Life != 40 || me.Life != 40 {
		t.Errorf("life %d / %d: damage before seven counters", me.Life, opp.Life)
	}
	// Six counters, then the flip makes seven: damage equal to her power, to each opponent.
	g.WithWriteLock(func() {
		if err := g.AddCounterForEffect(id, "+1/+1", 5); err != nil {
			t.Fatal(err)
		}
	})
	f245Flip(g)
	f245Flip(g)
	effectstest.MonSettle(t, g)
	if counters() != 7 {
		t.Fatalf("counters = %d, want 7", counters())
	}
	// The harness casts it with no printed power, so her power is the seven counters.
	power := effects.B31CurrentPowerOf(g, id)
	if power != 7 {
		t.Fatalf("power = %d, want 7 (seven +1/+1 counters)", power)
	}
	for _, o := range g.Seats[1:] {
		if o.Life != 40-power {
			t.Errorf("%s life = %d, want %d (damage equal to her power)", o.Name, o.Life, 40-power)
		}
	}
	if me.Life != 40 {
		t.Errorf("her controller lost life: %d", me.Life)
	}
}

func TestF245WeeklyPrincessLeavingStopsDayAndNight(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	id := effectstest.CastCatalogSpell(t, g, "The Weekly Princess", "Legendary Creature — Human Noble", f245PrincessOracle, nil)
	effectstest.MonSettle(t, g)
	f245Flip(g)
	effectstest.MonSettle(t, g)
	if !g.IsNight() {
		t.Fatalf("setup: %q, want night", g.DayNightDesignation())
	}
	effectstest.Destroy(t, g, id)
	effectstest.MonSettle(t, g)
	if got := g.DayNightDesignation(); got != game.DesignationNeither {
		t.Errorf("designation = %q after she left, want neither", got)
	}
}

func TestF245SyrCadianKnightsHaveLifelinkAndTheAbilitiesFollowTheClock(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[0]
	cadian := effectstest.PushCatalogPermanent(g, me.ID, "Syr Cadian, Knight Owl", "Legendary Creature — Bird Knight", f245CadianOracle, false)
	knight := effectstest.B12Creature(g, me.ID, "Knight of Test", "Creature — Human Knight", 2, 2)
	other := effectstest.B12Creature(g, me.ID, "Grizzly Bears", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, g.Seats[1].ID, "Foe Knight", "Creature — Human Knight", 2, 2)
	for id, want := range map[uuid.UUID]bool{cadian: true, knight: true, other: false, theirs: false} {
		if got := effectstest.HasEffectiveKeyword(t, g, id, "lifelink"); got != want {
			t.Errorf("lifelink on %s = %v, want %v", id, got, want)
		}
	}
	// Neither day nor night: neither ability.
	if err := effectstest.HobActivateStrict(t, g, me.ID, cadian, "{W}"); err == nil {
		t.Error("the vigilance ability was activated with neither day nor night")
	}
	g.WithWriteLock(func() { g.BecomeDayForEffect() })
	if err := effectstest.HobActivateStrict(t, g, me.ID, cadian, ""); err != nil {
		t.Fatalf("vigilance by day: %v", err)
	}
	effectstest.MonSettle(t, g)
	if !effectstest.HasEffectiveKeyword(t, g, cadian, "vigilance") {
		t.Error("no vigilance after the day ability")
	}
	if err := g.ActivateCatalogAbility(me.ID, cadian, 1, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("the flying ability was activated by day")
	}
	g.WithWriteLock(func() { g.BecomeNightForEffect() })
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{B}"); err != nil {
		t.Fatal(err)
	}
	if err := g.ActivateCatalogAbility(me.ID, cadian, 1, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("flying by night: %v", err)
	}
	effectstest.MonSettle(t, g)
	if !effectstest.HasEffectiveKeyword(t, g, cadian, "flying") {
		t.Error("no flying after the night ability")
	}
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{W}"); err != nil {
		t.Fatal(err)
	}
	if err := g.ActivateCatalogAbility(me.ID, cadian, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("the vigilance ability was activated by night")
	}
}
