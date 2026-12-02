package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d027_test.go — Scourge, gap batch d027 (#5608, S82): ten cards.

const (
	d027Breach    = "70d4f764-fca1-477a-9b0f-bbfcc1f7dfb1"
	d027Growth    = "0123b162-0413-4022-acc0-e5bd061d3fb4"
	d027Fangs     = "0131d2ac-d677-45fd-9729-a5428139cb5b"
	d027Scales    = "04628d92-bd5e-4aff-830d-7b302bd6459e"
	d027Shadow    = "c9708a12-96b5-43c1-ac2d-d6dc6b03beb7"
	d027Tyrant    = "6288865d-7f64-411f-a044-ca350cf6fb8d"
	d027Wings     = "85271333-af96-447a-8a16-9fadf0eaedb2"
	d027Stalker   = "d9410a82-1b7f-4f3a-a0fd-53099d7594ec"
	d027Edgewalk  = "71a7f695-06b9-461d-9646-ffb975b375fc"
	d027ExtraArms = "1470f614-88eb-4d3c-bc4f-270dfb512b6c"
)

func TestD027CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d027Breach: "Dimensional Breach", d027Growth: "Divergent Growth", d027Fangs: "Dragon Fangs",
		d027Scales: "Dragon Scales", d027Shadow: "Dragon Shadow", d027Tyrant: "Dragon Tyrant",
		d027Wings: "Dragon Wings", d027Stalker: "Dragonstalker", d027Edgewalk: "Edgewalker",
		d027ExtraArms: "Extra Arms",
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

func TestD027DragonAurasGiveTheirBonusAndKeyword(t *testing.T) {
	for _, tc := range []struct {
		name, oracle string
		power, tough int
		keyword      string
	}{
		{"Dragon Fangs", d027Fangs, 3, 3, "trample"},
		{"Dragon Scales", d027Scales, 3, 4, "vigilance"},
		{"Dragon Shadow", d027Shadow, 3, 2, "fear"},
		{"Dragon Wings", d027Wings, 2, 2, "flying"},
	} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
		effectstest.AuraCast(t, g, tc.name, tc.oracle, bear)
		if p, tt := effectstest.MkmMPPT(t, g, bear); p != tc.power || tt != tc.tough {
			t.Errorf("%s: host is %d/%d, want %d/%d", tc.name, p, tt, tc.power, tc.tough)
		}
		if !effectstest.HasEffectiveKeyword(t, g, bear, tc.keyword) {
			t.Errorf("%s: host lacks %s", tc.name, tc.keyword)
		}
	}
}

func TestD027DragonAurasReturnFromTheGraveyardWhenABigCreatureEnters(t *testing.T) {
	for _, tc := range []struct{ name, oracle string }{
		{"Dragon Fangs", d027Fangs}, {"Dragon Scales", d027Scales}, {"Dragon Shadow", d027Shadow}, {"Dragon Wings", d027Wings},
	} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
		aura := uuid.New()
		me.Graveyard.PushTop(game.Card{InstanceID: aura, Name: tc.name, TypeLine: effectstest.AuraTypeLine, OracleID: tc.oracle, Owner: me.ID, Controller: me.ID})
		small := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Five Drop", TypeLine: "Creature — Giant",
			ManaCost: "{4}{R}", Power: 5, Toughness: 5, Owner: opp.ID, Controller: opp.ID})
		g.WithWriteLock(func() { g.EmitEvent(game.Event{Kind: game.EventETB, CardID: small, Actor: opp.ID}) })
		effectstest.PassPriorityAroundTable(t, g)
		if g.Battlefield.Contains(aura) {
			t.Fatalf("%s: a mana value 5 creature brought it back", tc.name)
		}
		big := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Six Drop", TypeLine: "Creature — Giant",
			ManaCost: "{5}{R}", Power: 6, Toughness: 6, Owner: opp.ID, Controller: opp.ID})
		g.WithWriteLock(func() { g.EmitEvent(game.Event{Kind: game.EventETB, CardID: big, Actor: opp.ID}) })
		effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
		effectstest.PassPriorityAroundTable(t, g)
		if !g.Battlefield.Contains(aura) {
			t.Fatalf("%s did not return", tc.name)
		}
		if host := effectstest.AttachmentHostOf(t, g, aura); host.Kind != game.TargetCard || host.ID != big {
			t.Errorf("%s attached to %+v, want the big creature", tc.name, host)
		}
	}
}

func TestD027DragonstalkerHasFlyingAndProtectionFromDragons(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	id := effectstest.B12Push(g, g.Seats[0].ID, "Dragonstalker", "Creature — Bird Soldier", d027Stalker, 3, 3)
	if !effectstest.HasEffectiveKeyword(t, g, id, "flying") || !effectstest.HasEffectiveKeyword(t, g, id, "protection from Dragons") {
		t.Error("missing flying or protection from Dragons")
	}
}

func TestD027DragonTyrantFirebreathesAndMustBePaidForEachUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	tyrant := effectstest.B12Push(g, me.ID, "Dragon Tyrant", "Creature — Dragon", d027Tyrant, 6, 6)
	for _, kw := range []string{"flying", "trample", "double strike"} {
		if !effectstest.HasEffectiveKeyword(t, g, tyrant, kw) {
			t.Errorf("missing %s", kw)
		}
	}
	effectstest.B06AddMana(me, "R", "R")
	effectstest.RavB2MustActivate(t, g, me.ID, tyrant, 0, game.ActivateAbilityParams{})
	effectstest.RavB2MustActivate(t, g, me.ID, tyrant, 0, game.ActivateAbilityParams{})
	if p, _ := effectstest.MkmMPPT(t, g, tyrant); p != 8 {
		t.Errorf("power %d, want 8 after two {R}", p)
	}
	for _, pay := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		tyrant := effectstest.B12Push(g, me.ID, "Dragon Tyrant", "Creature — Dragon", d027Tyrant, 6, 6)
		effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
		effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
		if pay {
			effectstest.B06AddMana(me, "R", "R", "R", "R")
		}
		effectstest.PassPriorityAroundTable(t, g)
		if !effectstest.HasPayUnlessFor(g, me.ID) {
			t.Fatal("no pay prompt for the upkeep trigger")
		}
		effectstest.AnswerPayUnless(t, g, me.ID, pay)
		effectstest.PassPriorityAroundTable(t, g)
		if g.Battlefield.Contains(tyrant) != pay {
			t.Errorf("pay=%v: Tyrant on the battlefield = %v", pay, g.Battlefield.Contains(tyrant))
		}
	}
}

func TestD027EdgewalkerTakesTheColouredManaOffClericSpells(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.ToMainForCost(t, g)
	effectstest.B12Push(g, me.ID, "Edgewalker", "Creature — Human Cleric", d027Edgewalk, 2, 2)
	cleric := effectstest.HandCardFull(me, "Test Cleric", "Creature — Human Cleric", "{1}{W}{B}", "", []string{"W", "B"})
	effectstest.B06AddMana(me, "C")
	if err := g.CastSpell(me.ID, cleric, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("a Cleric costing {1}{W}{B} should cost {1}: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	bear := effectstest.HandCardFull(me, "Test Bear", "Creature — Bear", "{1}{W}", "", []string{"W"})
	effectstest.B06AddMana(me, "C")
	if err := g.CastSpell(me.ID, bear, game.CastSpellParams{Strict: true}); err == nil {
		t.Error("a non-Cleric was discounted")
	}
}

func TestD027ExtraArmsHitsAnyTargetWhenTheEnchantedCreatureAttacks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AuraCast(t, g, "Extra Arms", d027ExtraArms, bear)
	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Ogre", 4, 4)
	effectstest.B64ReadyToAttack(g, bear)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(bear, g.Seats[(g.Turn.ActiveSeat+2)%len(g.Seats)].ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.AnswerPickTarget(t, g, victim)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.DamageMarkedOn(g, victim); got != 2 {
		t.Errorf("the target has %d damage, want 2", got)
	}
}

func TestD027DivergentGrowthMakesLandsTapForAnyColour(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	forest := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Plains", TypeLine: "Basic Land — Plains", Owner: me.ID, Controller: me.ID})
	effectstest.CastCatalogSpell(t, g, "Divergent Growth", "Instant", d027Growth, nil)
	effectstest.PassPriorityAroundTable(t, g)
	for _, color := range []string{"R", "U"} {
		got := false
		for idx := 0; idx < 3 && !got; idx++ {
			g.WithWriteLock(func() { me.ManaPool.EmptyPool() })
			if err := g.ActivateManaAbility(me.ID, forest, idx, game.ManaAbilityParams{Colors: []string{color}}); err == nil && me.ManaPool.CountColor(color) == 1 {
				got = true
			}
			g.WithWriteLock(func() { _ = g.UntapTargetForEffect(forest) })
		}
		if !got {
			t.Errorf("the Plains cannot tap for %s", color)
		}
	}
}

func TestD027DimensionalBreachExilesEverythingAndReturnsOneCardAnUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	mineA := effectstest.B12Creature(g, me.ID, "Mine A", "Creature — Bear", 2, 2)
	mineB := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Dimensional Breach", "Sorcery", d027Breach, nil)
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{mineA, mineB, theirs} {
		if g.Battlefield.Contains(id) {
			t.Fatal("a permanent survived the Breach")
		}
	}
	oppSeat := (g.Turn.ActiveSeat + 1) % len(g.Seats)
	meSeat := g.Turn.ActiveSeat
	// The next player's upkeep returns the card they own.
	effectstest.AdvanceToUpkeepOfSeat(t, g, oppSeat)
	effectstest.PassPriorityAroundTable(t, g)
	returned := 0
	for _, c := range g.Battlefield.Cards {
		if c.Owner == opp.ID && c.Name == "Theirs" {
			returned++
		}
		if c.Owner == me.ID {
			t.Errorf("one of my cards came back on their upkeep: %s", c.Name)
		}
	}
	if returned != 1 {
		t.Fatalf("%d of the opponent's cards returned, want 1", returned)
	}
	// Mine: two cards, so the player chooses one on their own upkeep.
	effectstest.AdvanceToUpkeepOfSeat(t, g, meSeat)
	for i := 0; i < 4 && effectstest.ChooseCardsChoiceFor(g, me.ID) == nil; i++ {
		effectstest.PassPriorityAroundTable(t, g)
	}
	ask := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if ask == nil || len(ask.ChooseCards) != 2 {
		t.Fatalf("my upkeep should offer my two exiled cards, got %+v", ask)
	}
	exiled := ask.ChooseCards[0]
	effectstest.AnswerChooseCards(t, g, me.ID, exiled)
	effectstest.PassPriorityAroundTable(t, g)
	mine := 0
	for _, c := range g.Battlefield.Cards {
		if c.Owner == me.ID {
			mine++
		}
	}
	if mine != 1 {
		t.Errorf("%d of my cards returned, want exactly 1", mine)
	}
}
