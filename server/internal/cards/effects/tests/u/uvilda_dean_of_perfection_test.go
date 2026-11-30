package testsu

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Uvilda, Dean of Perfection // Nassari, Dean of Expression (#5458, seam
// exiled-card-grants).

const uvildaTestOracle = "63c4915f-5ad9-468f-95c5-d44f1b71631e"

func uvildaCard(owner uuid.UUID, face int) game.Card {
	c := game.Card{
		InstanceID: uuid.New(), OracleID: uvildaTestOracle, Layout: game.LayoutModalDFC,
		Owner: owner, Controller: owner, Faces: []game.Face{
			{Name: "Uvilda, Dean of Perfection", TypeLine: "Legendary Creature — Djinn Wizard", ManaCost: "{2}{U}", Colors: []string{"U"}, Power: 2, Toughness: 2},
			{Name: "Nassari, Dean of Expression", TypeLine: "Legendary Creature — Efreet Shaman", ManaCost: "{3}{R}{R}", Colors: []string{"R"}, Power: 4, Toughness: 4},
		},
	}
	c.SetFace(face)
	return c
}

func TestUvildaBothFacesAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		uvildaTestOracle:        "Uvilda, Dean of Perfection",
		uvildaTestOracle + "#1": "Nassari, Dean of Expression",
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

// uvildaRefineOne puts Uvilda on the battlefield, a {4}{U} sorcery and a
// creature card in hand, and activates the ability; returns the sorcery.
func uvildaRefineOne(t *testing.T, g *game.Game, me *game.Player) (uvilda, sorcery, bear uuid.UUID) {
	t.Helper()
	effectstest.AdvanceToMain(t, g)
	uvilda = effectstest.PushBattlefieldCardWithTimestamp(g, uvildaCard(me.ID, 0))
	sorcery, bear = uuid.New(), uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: sorcery, Name: "Big Sorcery", TypeLine: "Sorcery", ManaCost: "{4}{U}", Owner: me.ID, Controller: me.ID})
		me.Hand.PushTop(game.Card{InstanceID: bear, Name: "Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Owner: me.ID, Controller: me.ID})
	})
	if err := g.ActivateCatalogAbility(me.ID, uvilda, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	return uvilda, sorcery, bear
}

// TestUvildaExilesAnInstantOrSorceryWithThreeRefineCountersAndTheCountdown —
// only an instant or sorcery card is offered, it may be declined, and the
// card named lands in exile with three refine counters and the two granted
// abilities (CR 113.10).
func TestUvildaExilesAnInstantOrSorceryWithThreeRefineCountersAndTheCountdown(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	_, sorcery, bear := uvildaRefineOne(t, g, me)
	pick := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if pick == nil {
		t.Fatal("no prompt for the card to exile")
	}
	if !effectstest.HasID(pick.ChooseCards, sorcery) || effectstest.HasID(pick.ChooseCards, bear) || pick.ChooseMin != 0 || pick.ChooseMax != 1 {
		t.Fatalf("offered %v (%d..%d): want the sorcery only, up to one", pick.ChooseCards, pick.ChooseMin, pick.ChooseMax)
	}
	if err := g.ResolveChooseCards(pick.ID, me.ID, []uuid.UUID{bear}); err == nil {
		t.Fatal("exiled a creature card")
	}
	effectstest.AnswerChooseCards(t, g, me.ID, sorcery)
	if got := effectstest.CounterCountInExile(g, sorcery, "refine"); got != 3 {
		t.Fatalf("the exiled sorcery has %d refine counters, want 3", got)
	}
	var cd game.ExileCountdown
	g.WithWriteLock(func() {
		for _, c := range g.Exile.Cards {
			if c.InstanceID == sorcery {
				cd = c.ExileCountdown
			}
		}
	})
	if cd != (game.ExileCountdown{Counter: "refine", CostLess: 4}) {
		t.Errorf("the exiled sorcery's countdown is %+v, want refine, {4} less", cd)
	}
}

// TestUvildaDeclinedExilesNothing — "you may": the empty answer.
func TestUvildaDeclinedExilesNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	_, sorcery, _ := uvildaRefineOne(t, g, me)
	effectstest.AnswerChooseCards(t, g, me.ID)
	if !effectstest.InHandOf(me, sorcery) {
		t.Error("declining moved the sorcery")
	}
}

// TestUvildaCardCountsDownAndIsCastForFourLess — three of its owner's
// upkeeps take the counters off; the last removal offers the cast during
// that trigger's resolution (CR 608.2g), {4}{U} for {U} (CR 601.2f).
func TestUvildaCardCountsDownAndIsCastForFourLess(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	_, sorcery, _ := uvildaRefineOne(t, g, me)
	effectstest.AnswerChooseCards(t, g, me.ID, sorcery)
	for want := 2; want >= 0; want-- {
		effectstest.WalkToUpkeepOfSeat0(t, g)
		effectstest.PassPriorityAroundTable(t, g)
		if got := effectstest.CounterCountInExile(g, sorcery, "refine"); got != want {
			t.Fatalf("refine counters %d, want %d", got, want)
		}
		if want > 0 {
			if effectstest.ResolutionCastOfferFor(g, me.ID) != nil {
				t.Fatal("offered the cast before the last counter came off")
			}
			// Leave this upkeep so the walk reaches the next one.
			if _, err := g.AdvanceStep(); err != nil {
				t.Fatalf("advance: %v", err)
			}
		}
	}
	effectstest.MustResolutionCastOffer(t, g, me.ID, game.MayCastKeywordPaidCast, sorcery)
	if err := effectstest.CastThroughResolutionCast(t, g, me.ID, sorcery, game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("cast it with an empty pool")
	}
	effectstest.FloatForTest(g, me, "U")
	if err := effectstest.CastThroughResolutionCast(t, g, me.ID, sorcery, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast for {U}: %v", err)
	}
}

// TestNassariExilesEachOpponentsTopCardAndGrowsOnACastFromExile — the
// upkeep exile with its cast-any-colour window, and the +1/+1 counter for a
// spell cast from exile.
func TestNassariExilesEachOpponentsTopCardAndGrowsOnACastFromExile(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	nassari := effectstest.PushBattlefieldCardWithTimestamp(g, uvildaCard(me.ID, 1))
	effectstest.WalkToUpkeepOfSeat0(t, g)
	// Put on top now, so no draw step on the walk takes it.
	top := uuid.New()
	g.WithWriteLock(func() {
		opp.Library.PushTop(game.Card{InstanceID: top, Name: "Their Bolt", TypeLine: "Instant", ManaCost: "{R}", Owner: opp.ID, Controller: opp.ID})
	})
	exiled := g.Exile.Size()
	effectstest.PassPriorityAroundTable(t, g)
	if got := g.Exile.Size(); got != exiled+len(g.Seats)-1 {
		t.Fatalf("exile %d, want one card from each opponent (%d)", got, exiled+len(g.Seats)-1)
	}
	if !g.Exile.Contains(top) {
		t.Fatal("the opponent's top card was not exiled")
	}
	// Cast it with blue mana: "as though it were mana of any color".
	effectstest.FloatForTest(g, me, "U")
	if err := g.CastSpell(me.ID, top, game.CastSpellParams{FromZone: "exile"}); err != nil {
		t.Fatalf("cast from exile with any-colour mana: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountersOn(g, nassari, game.CounterPlusOne); got != 1 {
		t.Errorf("Nassari has %d +1/+1 counters, want 1", got)
	}
}
