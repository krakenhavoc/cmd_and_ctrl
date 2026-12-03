package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f158_test.go — gap7 batch f158 (#6479): Duh, Old Guard, Angelic
// Harold, Busted!, Decisions, Decisions, Alpha Guard and Aardwolf's
// Advantage, on S7-10's printed facts, driven through the engine.

const (
	f158Duh        = "609db174-fdd9-40ee-af72-d75c10b23fc6"
	f158OldGuard   = "e1819c5a-97ce-490b-81ab-1e3e23d942b3"
	f158Harold     = "4fed8066-4597-4ebb-ac88-6622cf007d81"
	f158Busted     = "69671d09-fbb6-4b85-a3d1-e9e52253ef6a"
	f158Decisions  = "378b29c5-9f63-420c-87f5-627f9fae2663"
	f158AlphaGuard = "5337b747-dc69-4fe4-9899-c1374e22aa79"
	f158Aardwolf   = "4c445455-5b91-4c22-8b3b-8cff4e97f00a"
)

func TestF158CardsAreFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f158Duh: "Duh", f158OldGuard: "Old Guard", f158Harold: "Angelic Harold", f158Busted: "Busted!",
		f158Decisions: "Decisions, Decisions", f158AlphaGuard: "Alpha Guard", f158Aardwolf: "Aardwolf's Advantage",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: %+v", name, spec)
		}
	}
}

func f158Table(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	return g, g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

// f158Creature puts a creature on the battlefield with the given printing.
func f158Creature(g *game.Game, owner uuid.UUID, name string, printed *game.PrintedFacts) uuid.UUID {
	id := effectstest.B12Creature(g, owner, name, "Creature — Bear", 2, 2)
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, id).Printed = printed })
	return id
}

func TestF158DuhOnlyTargetsReminderText(t *testing.T) {
	g, me, opp := f158Table(t)
	with := f158Creature(g, opp.ID, "Serra Angel", &game.PrintedFacts{ReminderText: true})
	without := f158Creature(g, opp.ID, "Bear", &game.PrintedFacts{SetCode: "ust"})
	token := f158Creature(g, opp.ID, "Token", nil)
	card := func() game.Card {
		return game.Card{Name: "Duh", TypeLine: "Instant", OracleID: f158Duh, Colors: []string{"B"}}
	}
	for _, bad := range []uuid.UUID{without, token} {
		id := uuid.New()
		c := card()
		c.InstanceID, c.Owner, c.Controller = id, me.ID, me.ID
		me.Hand.PushTop(c)
		if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(bad)}); err == nil {
			t.Fatal("Duh accepted a creature without reminder text")
		}
	}
	effectstest.CastFromHand(t, g, card(), game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(with)})
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.FindBattlefieldCardForTest(g, with) != nil {
		t.Error("the creature with reminder text survived")
	}
	if effectstest.FindBattlefieldCardForTest(g, without) == nil || effectstest.FindBattlefieldCardForTest(g, token) == nil {
		t.Error("another creature died")
	}
}

func TestF158OldGuardOnlyTapsCreaturesWithoutReminderText(t *testing.T) {
	g, me, opp := f158Table(t)
	guard := effectstest.PushCatalogPermanent(g, me.ID, "Old Guard", "Artifact Creature — Cyborg Soldier", f158OldGuard, false)
	with := f158Creature(g, opp.ID, "Serra Angel", &game.PrintedFacts{ReminderText: true})
	without := f158Creature(g, opp.ID, "Bear", &game.PrintedFacts{SetCode: "ust"})
	token := f158Creature(g, opp.ID, "Token", nil)
	effectstest.FloatForTest(g, me, "WW")
	if err := g.ActivateCatalogAbility(me.ID, guard, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(with)}); err == nil {
		t.Fatal("Old Guard tapped a creature with reminder text")
	}
	for _, id := range []uuid.UUID{without} {
		if err := g.ActivateCatalogAbility(me.ID, guard, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(id)}); err != nil {
			t.Fatalf("activate: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if c := effectstest.FindBattlefieldCardForTest(g, id); !c.Tapped {
			t.Error("the creature without reminder text should be tapped")
		}
	}
	// A token has no printing, so no reminder text: legal too (the guard
	// untaps first).
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, guard).Tapped = false })
	effectstest.FloatForTest(g, me, "W")
	if err := g.ActivateCatalogAbility(me.ID, guard, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(token)}); err != nil {
		t.Fatalf("a token is a creature without reminder text: %v", err)
	}
}

func TestF158AngelicHaroldPumpsLongNames(t *testing.T) {
	g, me, opp := f158Table(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Angelic Harold", "Legendary Creature — Angel Performer", f158Harold, false)
	three := effectstest.B12Creature(g, me.ID, "Wall of Bears", "Creature — Wall", 2, 2)
	hyphen := effectstest.B12Creature(g, me.ID, "Half-Orc Warrior", "Creature — Orc", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Wall of Bears", "Creature — Wall", 2, 2)
	if p := effectstest.EffectivePower(t, g, three); p != 3 {
		t.Errorf("a three-word name gets +1/+1: power %d, want 3", p)
	}
	if p := effectstest.EffectivePower(t, g, hyphen); p != 2 {
		t.Errorf("a hyphenated word is one word, so two words: power %d, want 2", p)
	}
	if p := effectstest.EffectivePower(t, g, theirs); p != 2 {
		t.Errorf("an opponent's creature is not pumped: power %d", p)
	}
}

func TestF158BustedTaxIsTheLongestNameAmongYourPermanents(t *testing.T) {
	for _, tc := range []struct {
		names []string
		want  string
	}{{[]string{"Bear", "Half-Orc"}, "{1}"}, {[]string{"Wall of Ice Bears", "Bear"}, "{4}"}, {[]string{"Phoebe, Head of S.N.E.A.K."}, "{4}"}} {
		g := effectstest.NewCatalogGame(t)
		caster, them := g.Seats[0], g.Seats[1]
		effectstest.ToMainForCost(t, g)
		for _, n := range tc.names {
			effectstest.B12Creature(g, them.ID, n, "Creature — Bear", 1, 1)
		}
		victim := effectstest.CastCatalogSpell(t, g, "Their Sorcery", "Sorcery", "", nil)
		spell := effectstest.HandCardFull(them, "Busted!", "Instant", "", f158Busted, []string{"U"})
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority to the responder: %v", err)
		}
		if err := g.CastSpell(them.ID, spell, game.CastSpellParams{Targets: effectstest.CardRefs(victim)}); err != nil {
			t.Fatalf("casting Busted!: %v", err)
		}
		effectstest.PassUntilTaxed(t, g, caster.ID)
		prompt := effectstest.AnswerPayUnless(t, g, caster.ID, false)
		if prompt.PayCost != tc.want {
			t.Errorf("%v: the tax is %q, want %s", tc.names, prompt.PayCost, tc.want)
		}
		if g.Stack.Contains(victim) {
			t.Error("a declined tax must counter the spell")
		}
	}
}

func TestF158DecisionsDecisions(t *testing.T) {
	g, me, _ := f158Table(t)
	deep := effectstest.PushLibraryTyped(me, "Deep Card", "Creature — Bear")
	third := effectstest.PushLibraryTyped(me, "Sun Rise", "Creature — Bear") // first word "Sun"
	second := effectstest.PushLibraryTyped(me, "Cast Iron", "Creature — Bear")
	first := effectstest.PushLibraryTyped(me, "Strong Back", "Creature — Bear")
	effectstest.CastFromHand(t, g, game.Card{Name: "Decisions, Decisions", TypeLine: "Sorcery", OracleID: f158Decisions}, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerAnchorWord(t, g, me.ID, "S")
	// Strong, Cast and Sun: "Strong" and "Cast" hold an S; "Sun" does too, so
	// all three. Choose a letter that splits them next time.
	for _, id := range []uuid.UUID{first, second, third} {
		if !me.Hand.Contains(id) {
			t.Errorf("a card with an S in its first word did not reach the hand")
		}
	}
	if me.Hand.Contains(deep) {
		t.Error("the fourth card was not revealed")
	}

	g2, me2, _ := f158Table(t)
	effectstest.PushLibraryTyped(me2, "Deep Card", "Creature — Bear")
	c3 := effectstest.PushLibraryTyped(me2, "Sun Rise", "Creature — Bear")
	c2 := effectstest.PushLibraryTyped(me2, "Cast Iron", "Creature — Bear")
	c1 := effectstest.PushLibraryTyped(me2, "Strong Back", "Creature — Bear")
	effectstest.CastFromHand(t, g2, game.Card{Name: "Decisions, Decisions", TypeLine: "Sorcery", OracleID: f158Decisions}, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g2)
	effectstest.AnswerAnchorWord(t, g2, me2.ID, "R")
	// Only "Strong" has an R in its first word.
	if !me2.Hand.Contains(c1) || me2.Hand.Contains(c2) || me2.Hand.Contains(c3) {
		t.Fatalf("only Strong Back holds an R: hand has c1=%v c2=%v c3=%v", me2.Hand.Contains(c1), me2.Hand.Contains(c2), me2.Hand.Contains(c3))
	}
	ask := effectstest.PutInLibraryChoiceFor(g2, me2.ID)
	if ask == nil {
		t.Fatal("the rest go on the bottom in any order: no ordering prompt")
	}
	if err := g2.ResolvePutInLibrary(ask.ID, me2.ID, []uuid.UUID{c2, c3}, nil); err != nil {
		t.Fatalf("ResolvePutInLibrary: %v", err)
	}
	for _, id := range []uuid.UUID{c2, c3} {
		if !me2.Library.Contains(id) {
			t.Error("a card that missed went somewhere other than the library")
		}
	}
	n := len(me2.Library.Cards)
	if me2.Library.Cards[0].InstanceID != c2 && me2.Library.Cards[0].InstanceID != c3 || n < 3 {
		t.Errorf("the rest are not on the bottom of the library")
	}
}

func TestF158AlphaGuardUntapsOnlyTheChosenLetter(t *testing.T) {
	g, me, _ := f158Table(t)
	guard := effectstest.CastCatalogSpell(t, g, "Alpha Guard", "Creature — Elf Employee", f158AlphaGuard, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerAnchorWord(t, g, me.ID, "G")
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, guard).SummonedThisTurn = false })
	forest := effectstest.PushCatalogPermanent(g, me.ID, "Gnome Den", "Land", "", false)
	island := effectstest.PushCatalogPermanent(g, me.ID, "Island", "Basic Land — Island", "", false)
	g.WithWriteLock(func() {
		effectstest.FindBattlefieldCardForTest(g, forest).Tapped = true
		effectstest.FindBattlefieldCardForTest(g, island).Tapped = true
	})
	// Only the G row exists: a permanent whose name does not start with G is
	// refused, and the guard itself ("Alpha Guard") is never "another".
	if err := g.ActivateCatalogAbility(me.ID, guard, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(island)}); err == nil {
		t.Fatal("the guard untapped a permanent whose name does not start with the chosen letter")
	}
	if err := g.ActivateCatalogAbility(me.ID, guard, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(forest)}); err != nil {
		t.Fatalf("the G row untaps Gnome Den: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.FindBattlefieldCardForTest(g, forest); c.Tapped {
		t.Error("Gnome Den should be untapped")
	}
}

func TestF158AardwolfsAdvantage(t *testing.T) {
	g, me, _ := f158Table(t)
	mine := effectstest.B12Creature(g, me.ID, "Aardvark", "Creature — Bear", 2, 2)
	effectstest.CastFromHand(t, g, game.Card{Name: "Aardwolf's Advantage", TypeLine: "Sorcery", OracleID: f158Aardwolf}, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.FindBattlefieldCardForTest(g, mine)
	if c.CurrentPower() != 4 || !game.HasKeyword(c, game.KeywordAlphaStrike) {
		t.Fatalf("+2/+0 and alpha strike: %d, %v", c.CurrentPower(), c.Keywords)
	}
}
