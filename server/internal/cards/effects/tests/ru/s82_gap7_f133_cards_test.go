package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f133_cards_test.go — S82 GAP7 batch f133 (#6479): Alchemy Wilds
// of Eldraine cards built on seam S7-04 (perpetual changes).

const (
	f133TortoiseOracle = "5ff9d055-c7e4-4015-8403-9801516a2605"
	f133ThroneOracle   = "f46f8959-6c99-4801-87a7-ec18d391e802"
	f133PigOracle      = "9ed5d67f-f976-4a67-98ed-df91c640cd74"
)

func TestF133EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f133TortoiseOracle: "Steady Tortoise", f133TortoiseOracle + "#1": "Harried Dash",
		f133ThroneOracle: "Talion's Throneguard", f133PigOracle: "Third Little Pig",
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

func f133Card(g *game.Game, id uuid.UUID) game.Card {
	var c game.Card
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, _ = g.LookupCardForEffect(id)
	})
	return c
}

func f133Zone(g *game.Game, id uuid.UUID) game.ZoneKind {
	if z := g.FindCardZoneForEffect(id); z != nil {
		return z.Kind
	}
	return ""
}

// --- Steady Tortoise // Harried Dash ----------------------------------------

func TestF133SteadyTortoiseGrowsOnceEachTimeYouAttackEvenInExile(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	tortoise := effectstest.B27Push(g, me.ID, "Steady Tortoise", "Creature — Turtle", f133TortoiseOracle, "{4}{G}", 3, 3, "G")
	a := effectstest.B12Creature(g, me.ID, "Bear A", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, me.ID, "Bear B", "Creature — Bear", 2, 2)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.DeclareAttack(t, g, opp.ID, a, b)
	effectstest.PassPriorityAroundTable(t, g)
	if p := f133Card(g, tortoise).Effective().Power; p != 4 {
		t.Errorf("after one attack with two creatures the Tortoise has power %d, want 4 (one trigger)", p)
	}
	// In exile it still triggers on the next attack... after it is exiled.
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneExile}, tortoise); err != nil {
		t.Fatalf("exile: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p := f133Card(g, tortoise).Effective().Power; p != 4 {
		t.Errorf("exiling changed the perpetual power: %d", p)
	}
}

func TestF133HarriedDashMakesAHastyRabbit(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.FillPoolColored(me, "R", 1)
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Harried Dash", TypeLine: "Sorcery — Adventure", Layout: game.LayoutAdventure,
		OracleID: f133TortoiseOracle + "#1", ManaCost: "{R}", Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	var rabbit game.Card
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Rabbit" && c.Controller == me.ID {
			rabbit = c
		}
	}
	if rabbit.InstanceID == uuid.Nil {
		t.Fatal("no Rabbit token")
	}
	lc := effectstest.LayeredCard(t, g, rabbit.InstanceID)
	if lc.CurrentPower() != 1 || lc.CurrentToughness() != 1 || !game.HasKeyword(&lc, "haste") {
		t.Errorf("Rabbit %d/%d haste=%v", lc.CurrentPower(), lc.CurrentToughness(), game.HasKeyword(&lc, "haste"))
	}
}

// --- Third Little Pig --------------------------------------------------------

func TestF133ThirdLittlePigGrowsOnAConjureBatchFromTheBattlefieldAndGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	pig := effectstest.B27Push(g, me.ID, "Third Little Pig", "Creature — Boar", f133PigOracle, "{1}{B/G}", 2, 2, "B", "G")
	conjure := func() {
		g.WithWriteLock(func() {
			_, err := g.ConjureForEffect(game.ConjureSpec{Player: me.ID, Source: pig, Names: []string{"Lightning Bolt", "Lightning Bolt"}, Zone: game.ZoneHand})
			if err != nil {
				t.Fatalf("conjure: %v", err)
			}
		})
		effectstest.PassPriorityAroundTable(t, g)
	}
	conjure()
	if p := f133Card(g, pig).CurrentPower(); p != 3 {
		t.Errorf("after a two-card conjure the Pig has power %d, want 3 (one trigger)", p)
	}
	effectstest.KillCreature(t, g, me.ID, pig)
	conjure()
	if p := f133Card(g, pig).Effective().Power; p != 4 {
		t.Errorf("in the graveyard the Pig has power %d, want 4", p)
	}
}

// --- Talion's Throneguard ----------------------------------------------------

func f133Throneguard(t *testing.T, g *game.Game, bargained bool, target uuid.UUID) {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Talion's Throneguard", TypeLine: "Creature — Faerie Wizard", OracleID: f133ThroneOracle,
		ManaCost: "{2}{U}{U}", Power: 4, Toughness: 2, Owner: me.ID, Controller: me.ID})
	params := game.CastSpellParams{}
	if bargained {
		token := effectstest.B12Permanent(g, me.ID, "Treasure", "Token Artifact — Treasure")
		params = game.CastSpellParams{OptionalCosts: []int{0}, SacrificeIDs: []uuid.UUID{token}}
	}
	if err := g.CastSpell(me.ID, id, params); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestPickTarget(g, me.ID) != nil {
		effectstest.AnswerTriggerTargets(t, g, me.ID, target)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

func TestF133ThroneguardBargainedBouncesAndMakesTheCardCostTwoMore(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	ogre := effectstest.B27Push(g, opp.ID, "Ogre", "Creature — Ogre", "", "{3}{R}", 3, 3, "R")
	f133Throneguard(t, g, true, ogre)
	if f133Zone(g, ogre) != game.ZoneHand {
		t.Fatalf("the Ogre is in %q, want its owner's hand", f133Zone(g, ogre))
	}
	mods := game.SelfCostModifiersFor(f133Card(g, ogre))
	if len(mods) != 1 || mods[0].Kind != game.CostIncrease {
		t.Errorf("the bounced card has cost changes %+v, want one increase", mods)
	}
}

func TestF133ThroneguardUnbargainedOnlyBounces(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	ogre := effectstest.B27Push(g, opp.ID, "Ogre", "Creature — Ogre", "", "{3}{R}", 3, 3, "R")
	f133Throneguard(t, g, false, ogre)
	if f133Zone(g, ogre) != game.ZoneHand {
		t.Fatalf("the Ogre is in %q, want its owner's hand", f133Zone(g, ogre))
	}
	if mods := game.SelfCostModifiersFor(f133Card(g, ogre)); len(mods) != 0 {
		t.Errorf("an unbargained bounce granted %+v", mods)
	}
}

func TestF133ThroneguardReturnsASpellToItsOwnersHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.FillPoolColored(me, "R", 1)
	spell := effectstest.P1g2Cast(t, g, "Shock", "Instant", "", "{R}", game.CastSpellParams{Strict: true})
	// Flash the Throneguard in response; it resolves first and returns the spell.
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Talion's Throneguard", TypeLine: "Creature — Faerie Wizard", OracleID: f133ThroneOracle,
		ManaCost: "{2}{U}{U}", Power: 4, Toughness: 2, Owner: me.ID, Controller: me.ID})
	token := effectstest.B12Permanent(g, me.ID, "Treasure", "Token Artifact — Treasure")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{OptionalCosts: []int{0}, SacrificeIDs: []uuid.UUID{token}}); err != nil {
		t.Fatalf("flash cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestPickTarget(g, me.ID) != nil {
		effectstest.AnswerTriggerTargets(t, g, me.ID, spell)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if f133Zone(g, spell) != game.ZoneHand {
		t.Fatalf("the spell is in %q, want its owner's hand", f133Zone(g, spell))
	}
	if mods := game.SelfCostModifiersFor(f133Card(g, spell)); len(mods) != 1 {
		t.Errorf("the returned spell has cost changes %+v, want one", mods)
	}
}
