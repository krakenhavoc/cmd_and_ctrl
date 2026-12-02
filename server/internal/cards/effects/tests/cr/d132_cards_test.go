package testscr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 gap batch d132 (#5465): Dairy Cow, Can't Quite Recall, Chatzuk.

const (
	d132CowOracle     = "00bc1215-553d-40ae-b0e6-681b2d289a0a"
	d132RecallOracle  = "e6d0e62e-2262-4071-95b3-4ad39a3997f5"
	d132ChatzukOracle = "593f3e97-9756-4cd8-895e-aff6b6d25072"
)

func TestD132EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d132CowOracle:     "Dairy Cow",
		d132RecallOracle:  "Can't Quite Recall",
		d132ChatzukOracle: "Chatzuk, Mighty Guitarist",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s registration: %+v", name, spec)
		}
	}
}

// d132CastCow casts a real-shaped Dairy Cow (2/1) from the active player's hand.
func d132CastCow(t *testing.T, g *game.Game) uuid.UUID {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Dairy Cow", TypeLine: "Creature — Cow", ManaCost: "{G}", Power: 2, Toughness: 1,
		OracleID: d132CowOracle, Owner: me.ID, Controller: me.ID})
	effectstest.FloatMana(t, g, me, "{G}")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast the Cow: %v", err)
	}
	return id
}

// Five milk counters for each Forest and/or Plant you control: a basic Forest, a
// dual land with the Forest type, a Plant creature and a permanent that is both
// count once each (20 counters); an opponent's Forest and an Island count for
// nothing.
func TestD132DairyCowEntersWithFiveMilkCountersPerForestOrPlant(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.PushPermanent(g, me.ID, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	effectstest.PushPermanent(g, me.ID, game.Card{Name: "Stomping Ground", TypeLine: "Land — Mountain Forest"})
	effectstest.PushPermanent(g, me.ID, game.Card{Name: "Wall of Roots", TypeLine: "Creature — Plant Wall", Power: 0, Toughness: 5})
	effectstest.PushPermanent(g, me.ID, game.Card{Name: "Both", TypeLine: "Creature — Forest Plant", Power: 1, Toughness: 1})
	effectstest.PushPermanent(g, me.ID, game.Card{Name: "Island", TypeLine: "Basic Land — Island"})
	effectstest.PushPermanent(g, opp.ID, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	cow := d132CastCow(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := effectstest.BattlefieldCard(g, cow)
	if !ok {
		z := g.FindCardZoneForEffect(cow)
		t.Fatalf("the Cow did not enter; zone %+v", z)
	}
	if got := c.Counters["milk"]; got != 20 {
		t.Fatalf("milk counters = %d, want 20 (four of my Forests/Plants)", got)
	}
}

func TestD132DairyCowWithNoForestsHasNoCounters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	cow := d132CastCow(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := effectstest.BattlefieldCard(g, cow)
	if !ok || c.Counters["milk"] != 0 {
		t.Fatalf("on battlefield %v with %d milk counters, want 0", ok, c.Counters["milk"])
	}
}

// Target player draws three: an opponent can be the target.
func TestD132CantQuiteRecallLetsTheTargetDrawThree(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.AuraSeedLibrary(opp, 5)
	before := opp.Hand.Size()
	effectstest.CastCatalogSpell(t, g, "Can't Quite Recall", "Instant", d132RecallOracle, []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	if got := opp.Hand.Size() - before; got != 3 {
		t.Fatalf("the target drew %d cards, want 3", got)
	}
}

// A creature spell with banding costs {2} less; one without does not.
func TestD132ChatzukDiscountsCreatureSpellsWithBanding(t *testing.T) {
	g, me, _ := effectstest.P7Table(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Chatzuk, Mighty Guitarist", "Legendary Creature — Human Bard", d132ChatzukOracle, false)
	banded := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: banded, Name: "Banded Guard", TypeLine: "Creature — Soldier", ManaCost: "{3}{W}",
		Power: 2, Toughness: 2, Keywords: []string{game.KeywordBanding}, Owner: me.ID, Controller: me.ID})
	plain := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: plain, Name: "Plain Guard", TypeLine: "Creature — Soldier", ManaCost: "{3}{W}",
		Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	effectstest.FloatMana(t, g, me, "{W}{C}")
	if err := g.CastSpell(me.ID, plain, game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("a creature spell without banding was discounted")
	}
	if err := g.CastSpell(me.ID, banded, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("the banding creature spell was not discounted by {2}: %v", err)
	}
}

// A band of three attackers triggers ONCE: each of them gets +3/+3. A lone
// attacker does not trigger it.
func TestD132ChatzukPumpsTheWholeBandByItsSize(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%4]
	chatzuk := effectstest.B12Push(g, me.ID, "Chatzuk, Mighty Guitarist", "Legendary Creature — Human Bard", d132ChatzukOracle, 2, 2)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	ogre := effectstest.PushPermanent(g, me.ID, game.Card{Name: "Ogre", TypeLine: "Creature — Ogre", Power: 3, Toughness: 3, Keywords: []string{game.KeywordBanding}})
	loner := effectstest.B12Creature(g, me.ID, "Loner", "Creature — Elk", 1, 1)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	decls := []game.AttackDeclaration{
		{Attacker: chatzuk, Target: opp.ID, Band: 1},
		{Attacker: bear, Target: opp.ID, Band: 1},
		{Attacker: ogre, Target: opp.ID, Band: 1},
		{Attacker: loner, Target: opp.ID},
	}
	if _, err := g.DeclareAttackersWith(decls, game.DeclareAttackersParams{}); err != nil {
		t.Fatalf("declare the band: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for id, want := range map[uuid.UUID]int{chatzuk: 5, bear: 5, ogre: 6, loner: 1} {
		if got := effectstest.LayeredCard(t, g, id).Effective().Power; got != want {
			t.Errorf("%s has power %d, want %d", effectstest.LayeredCard(t, g, id).Name, got, want)
		}
	}
}

func TestD132ChatzukDoesNotTriggerForALoneAttacker(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%4]
	chatzuk := effectstest.B12Push(g, me.ID, "Chatzuk, Mighty Guitarist", "Legendary Creature — Human Bard", d132ChatzukOracle, 2, 2)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if _, err := g.DeclareAttackersWith([]game.AttackDeclaration{
		{Attacker: chatzuk, Target: opp.ID},
		{Attacker: bear, Target: opp.ID},
	}, game.DeclareAttackersParams{}); err != nil {
		t.Fatalf("declare: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LayeredCard(t, g, bear).Effective().Power; got != 2 {
		t.Fatalf("an unbanded attacker has power %d, want 2", got)
	}
}
