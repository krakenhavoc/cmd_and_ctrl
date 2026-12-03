package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f065_test.go — Unknown Event, S82 gap7 batch f065 (#6479).

const (
	f065Oilskelion = "61654a2b-bd08-424b-bc67-7220524470f8"
	f065OldWay     = "0190a71b-93cc-4052-9cc6-b0019ea14d26"
	f065OneDoes    = "430fd12c-cbcc-42af-a36a-5df0232f5112"
	f065Skullclamp = "6da2b7c2-e04d-43c4-9cbb-0bc17feb060d"
	f065OutOfTown  = "3c0ab275-d31f-4ded-8330-40cf0ce9a88b"
	f065PeelOut    = "39b29539-ea4a-4a16-ac83-adf648918366"
	f065Adapter    = "5d86c92f-5d52-43de-92b4-3040db598efc"
	f065Broodstar  = "00268072-af77-40d2-8d2d-c02426575ee1"
)

func TestF065EveryBuiltCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f065Oilskelion: "Oilskelion", f065OldWay: "Old Way Phyrexian", f065OneDoes: "One Does Not",
		f065Skullclamp: "Original Skullclamp", f065OutOfTown: "Out of Town", f065PeelOut: "Peel Out",
		f065Adapter: "Phyrexian Adapter", f065Broodstar: "Phyrexian Broodstar",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered=%v name=%q completeness=%s caveats=%v", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func f065Cast(t *testing.T, g *game.Game, p *game.Player, c game.Card, params game.CastSpellParams) uuid.UUID {
	t.Helper()
	c.InstanceID = uuid.New()
	c.Owner, c.Controller = p.ID, p.ID
	g.WithWriteLock(func() { p.Hand.PushTop(c) })
	if err := g.CastSpell(p.ID, c.InstanceID, params); err != nil {
		t.Fatalf("cast %s: %v", c.Name, err)
	}
	return c.InstanceID
}

func f065Subtypes(g *game.Game, id uuid.UUID) (out []string) {
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID == id {
				out = append([]string(nil), c.Effective().Subtypes...)
			}
		}
	})
	return out
}

func TestF065OilskelionEntersWithAnOilCounterPerColourAndPings(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	victim := effectstest.B12Creature(g, opp.ID, "Rat", "Creature — Rat", 1, 1)
	effectstest.B10AddMana(me, "R", "R", "G", "G", "W")
	sk := f065Cast(t, g, me, game.Card{Name: "Oilskelion", TypeLine: "Creature — Construct", ManaCost: "{5}", OracleID: f065Oilskelion, Power: 4, Toughness: 4}, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.B12Counter(t, g, sk, "oil"); got != 3 {
		t.Fatalf("oil counters = %d, want 3 (red, green and white were spent)", got)
	}
	if err := effectstest.ActivateOn(t, g, me.ID, sk, 0, victim); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(victim) {
		t.Error("the pinged creature survived")
	}
	if got := effectstest.B12Counter(t, g, sk, "oil"); got != 2 {
		t.Errorf("oil counters after the ping = %d, want 2", got)
	}
}

func TestF065OilskelionMonoColouredPaymentGivesOneCounter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.B10AddMana(me, "R", "R", "R", "R", "R")
	sk := f065Cast(t, g, me, game.Card{Name: "Oilskelion", TypeLine: "Creature — Construct", ManaCost: "{5}", OracleID: f065Oilskelion, Power: 4, Toughness: 4}, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.B12Counter(t, g, sk, "oil"); got != 1 {
		t.Fatalf("oil counters = %d, want 1", got)
	}
}

func TestF065OriginalSkullclampGivesPlusOnePlusOneAndDrawsTwo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	clamp := effectstest.B12Push(g, me.ID, "Original Skullclamp", "Artifact — Equipment", f065Skullclamp, 0, 0)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.B10AddMana(me, "R")
	if err := effectstest.ActivateOn(t, g, me.ID, clamp, 0, bear); err != nil {
		t.Fatalf("equip: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.PtOf(t, g, bear); p != 3 || tough != 3 {
		t.Fatalf("equipped bear is %d/%d, want 3/3", p, tough)
	}
	hand := me.Hand.Size()
	effectstest.B12Bolt(t, g, game.TargetRef{Kind: game.TargetCard, ID: bear})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bear) {
		t.Fatal("the bear survived a Lightning Bolt")
	}
	if got := me.Hand.Size(); got != hand+2 {
		t.Errorf("hand = %d, want %d (drew two)", got, hand+2)
	}
}

func TestF065OneDoesNotGivesNonbasicLandwalk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.B10AddMana(me, "U", "U")
	f065Cast(t, g, me, game.Card{Name: "One Does Not", TypeLine: "Enchantment — Aura", ManaCost: "{1}{U}", OracleID: f065OneDoes},
		game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}}})
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasEffectiveAbility(t, g, bear, "nonbasic landwalk") {
		t.Error("the enchanted creature lacks nonbasic landwalk")
	}
	spec, _ := effects.Lookup(f065OneDoes)
	if len(spec.UntapStepRestrictions) != 1 {
		t.Errorf("untap restrictions = %d, want 1", len(spec.UntapStepRestrictions))
	}
}

func TestF065OldWayPhyrexianTradesToxicForInfect(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	toxic := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Toxic Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2,
		Owner: me.ID, Controller: me.ID, Keywords: []string{"toxic 2"}})
	plain := effectstest.B12Creature(g, me.ID, "Plain Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Their Toxic Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2,
		Owner: opp.ID, Controller: opp.ID, Keywords: []string{"toxic 2"}})
	effectstest.B12Push(g, me.ID, "Old Way Phyrexian", "Creature — Phyrexian Cleric", f065OldWay, 2, 2)
	g.RunStateChecksForTest()
	abs := effectstest.EffectiveAbilities(t, g, toxic)
	if effectstest.HasKeyword(abs, "toxic 2") || !effectstest.HasKeyword(abs, "infect") {
		t.Errorf("a toxic creature you control has %v, want infect and no toxic", abs)
	}
	if effectstest.HasKeyword(effectstest.EffectiveAbilities(t, g, plain), "infect") {
		t.Error("a creature without toxic gained infect")
	}
	if abs := effectstest.EffectiveAbilities(t, g, theirs); !effectstest.HasKeyword(abs, "toxic 2") || effectstest.HasKeyword(abs, "infect") {
		t.Errorf("an opponent's toxic creature has %v, want toxic 2 and no infect", abs)
	}
}

func TestF065PeelOutPreventsCombatDamageAndMakesABanana(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.B10AddMana(me, "G", "G")
	f065Cast(t, g, me, game.Card{Name: "Peel Out", TypeLine: "Instant", ManaCost: "{1}{G}", OracleID: f065PeelOut}, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if n, _ := effectstest.CountTokensNamed(g, me.ID, "Banana"); n != 1 {
		t.Errorf("Bananas = %d, want 1", n)
	}
	atk := effectstest.B12Creature(g, g.Seats[1].ID, "Attacker", "Creature — Bear", 2, 2)
	def := effectstest.B12Creature(g, me.ID, "Defender", "Creature — Bear", 2, 5)
	if err := g.MarkCombatDamage(atk, def, 2); err != nil {
		t.Fatalf("MarkCombatDamage: %v", err)
	}
	if got := effectstest.B12Card(t, g, def).DamageMarked; got != 0 {
		t.Errorf("combat damage marked after Peel Out = %d, want 0", got)
	}
}

func TestF065OutOfTownExilesUntilItLeavesAndSacrificesToTheOwnersTown(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp, third := g.Seats[0], g.Seats[1], g.Seats[2]
	effectstest.AdvanceToMain(t, g)
	victim := effectstest.B12Creature(g, opp.ID, "Rat", "Creature — Rat", 1, 1)
	effectstest.B10AddMana(me, "W")
	town := f065Cast(t, g, me, game.Card{Name: "Out of Town", TypeLine: "Enchantment", ManaCost: "{W}", OracleID: f065OutOfTown}, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PickTriggerTarget(t, g, me.ID, victim)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.B12ZoneOf(g, victim) != game.ZoneExile {
		t.Fatalf("the creature is in %q, want exile", effectstest.B12ZoneOf(g, victim))
	}
	mk := func(p uuid.UUID) {
		g.WithWriteLock(func() {
			_ = g.CreateTokenForEffect(p, game.Card{Name: "Town", TypeLine: "Token Land — Town"}, 1)
		})
		effectstest.PassPriorityAroundTable(t, g)
	}
	mk(third.ID)
	mk(me.ID)
	if !g.Battlefield.Contains(town) {
		t.Fatal("a Town controlled by someone else sacrificed the enchantment")
	}
	mk(opp.ID)
	if g.Battlefield.Contains(town) {
		t.Fatal("the exiled card's owner's Town did not sacrifice the enchantment")
	}
	back := false
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Rat" && c.Controller == opp.ID {
			back = true
		}
	}
	if !back {
		t.Error("the exiled creature did not return under its owner's control")
	}
}

func TestF065BroodstarCountsPhyrexiansAndHasAffinity(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.B12Creature(g, me.ID, "Phyrexian One", "Creature — Phyrexian Horror", 1, 1)
	effectstest.B12Creature(g, me.ID, "Phyrexian Two", "Artifact Creature — Phyrexian Thopter", 1, 1)
	effectstest.B12Creature(g, opp.ID, "Their Phyrexian", "Creature — Phyrexian", 1, 1)
	effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	star := effectstest.B12Push(g, me.ID, "Phyrexian Broodstar", "Creature — Phyrexian Beast", f065Broodstar, 0, 0)
	if p, tough := effectstest.PtOf(t, g, star); p != 3 || tough != 3 {
		t.Errorf("Broodstar is %d/%d, want 3/3 (itself and two others)", p, tough)
	}
	// {6}{U}{U} less {1} per Phyrexian: with three Phyrexians out, {5}{U}{U}
	// is five generic less... three of the six generic.
	effectstest.B10AddMana(me, "U", "U", "C", "C", "C")
	f065Cast(t, g, me, game.Card{Name: "Phyrexian Broodstar", TypeLine: "Creature — Phyrexian Beast", ManaCost: "{6}{U}{U}", OracleID: f065Broodstar, Power: 0, Toughness: 0},
		game.CastSpellParams{Strict: true})
}

func TestF065AdapterMakesIncubatorsEveryTokenTypeAndGrantsTheirAbilities(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.B12Push(g, me.ID, "Phyrexian Adapter", "Creature — Phyrexian Wizard", f065Adapter, 1, 3)
	var mine, theirs uuid.UUID
	g.WithWriteLock(func() {
		_ = g.CreateTokenForEffect(me.ID, effects.IncubatorToken(), 1)
		_ = g.CreateTokenForEffect(opp.ID, effects.IncubatorToken(), 1)
	})
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Incubator" && c.Controller == me.ID {
			mine = c.InstanceID
		}
		if c.Name == "Incubator" && c.Controller == opp.ID {
			theirs = c.InstanceID
		}
	}
	g.RunStateChecksForTest()
	got := f065Subtypes(g, mine)
	for _, want := range []string{"Incubator", "Food", "Blood", "Clue", "Treasure", "Powerstone"} {
		if !containsString(got, want) {
			t.Errorf("my Incubator subtypes = %v, missing %s", got, want)
		}
	}
	if other := f065Subtypes(g, theirs); containsString(other, "Treasure") {
		t.Errorf("an opponent's Incubator became a Treasure: %v", other)
	}
	// It is a Clue now: {2}, sacrifice it, draw a card.
	hand := me.Hand.Size()
	effectstest.B10AddMana(me, "C", "C")
	drawn := false
	for idx := 0; idx < 6 && !drawn; idx++ {
		if err := g.ActivateCatalogAbility(me.ID, mine, idx, game.ActivateAbilityParams{Strict: true}); err == nil {
			effectstest.PassPriorityAroundTable(t, g)
			drawn = me.Hand.Size() == hand+1 || !g.Battlefield.Contains(mine)
		}
	}
	if !drawn {
		t.Error("no granted ability could be activated")
	}
}

func containsString(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
