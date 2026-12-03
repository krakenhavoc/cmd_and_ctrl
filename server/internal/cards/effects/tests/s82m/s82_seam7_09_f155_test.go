package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam7_09_f155_test.go — gap7 batch f155 (#6479): the Unstable hosts
// Shaggy Camel, Numbing Jellyfish and Voracious Vacuum, the augments Rhino-
// and Robo-, the spells Success! and Really Epic Punch, and Teacher's Pet,
// driven through the engine on the S7-09 seam. Shaggy Camel is the host the
// augments combine with: its enters effect pumps your creatures, so each
// combined trigger is seen as a +1/+1 on a bystander.

const (
	f155Camel     = "e8492964-e4ff-480c-9350-656e8c71b816"
	f155Jellyfish = "24b056cf-e4f0-4fca-bbde-6e452ebd2036"
	f155Vacuum    = "ecd567aa-cbf0-4fc2-872c-a5c08ba60f52"
	f155Rhino     = "7c5c5b63-deb7-4111-a0ab-bbc0ee12dee3"
	f155Robo      = "45f13c9d-cdbe-42c4-9563-cf539fe7e075"
	f155Success   = "d877800d-75a2-46b3-a3e4-008ea70c9543"
	f155Punch     = "ff5cca8e-302f-47a3-8df8-fa3c04bd5c73"
	f155Pet       = "e2794c12-c375-4e95-94ad-51901499c35f"
)

func TestF155CardsAreFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f155Camel: "Shaggy Camel", f155Jellyfish: "Numbing Jellyfish", f155Vacuum: "Voracious Vacuum",
		f155Rhino: "Rhino-", f155Robo: "Robo-", f155Success: "Success!", f155Punch: "Really Epic Punch", f155Pet: "Teacher's Pet",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: %+v", name, spec)
		}
	}
	for _, oracle := range []string{f155Camel, f155Jellyfish, f155Vacuum} {
		spec, _ := effects.Lookup(oracle)
		if len(spec.Triggered) != 1 || !spec.Triggered[0].HostEffect {
			t.Errorf("%s: one host enters trigger, got %+v", spec.Name, spec.Triggered)
		}
	}
	for _, oracle := range []string{f155Rhino, f155Robo} {
		spec, _ := effects.Lookup(oracle)
		if spec.AugmentTrigger == nil || spec.AugmentText == "" || len(spec.Activated) != 1 || !spec.Activated[0].SorcerySpeed {
			t.Errorf("%s: an augment condition and one sorcery-speed ability", spec.Name)
		}
	}
}

func f155CamelCard() game.Card {
	return s709Host("Shaggy Camel", "Host Creature — Camel", "{3}{W}", f155Camel, []string{"W"}, 3, 3)
}

func f155Run(t *testing.T, g *game.Game, me *game.Player, target uuid.UUID) {
	t.Helper()
	for i := 0; i < 40; i++ {
		if target != uuid.Nil {
			if g.PlayerByIDForEffect(target) != nil {
				effectstest.AnswerPickTargetPlayerIfOpen(t, g, target)
			} else {
				effectstest.AnswerPickTargetIfOpen(t, g, target)
			}
		}
		if effectstest.OwedMays(g, me.ID) > 0 {
			effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
		}
		if len(g.StackMeta) == 0 && len(g.PendingTriggers) == 0 && len(g.PendingChoices) == 0 {
			return
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	t.Fatal("the table never settled")
}

func f155Power(g *game.Game, id uuid.UUID) int {
	c := effectstest.FindBattlefieldCardForTest(g, id)
	if c == nil {
		return -1
	}
	return c.CurrentPower()
}

func TestF155ShaggyCamelPumpsYourCreatures(t *testing.T) {
	g, me, opp := s709Table(t)
	mine := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	s709Give(g, me, "W", "W", "W", "W")
	camel := effectstest.CastFromHand(t, g, f155CamelCard(), game.CastSpellParams{Strict: true})
	f155Run(t, g, me, uuid.Nil)
	if f155Power(g, mine) != 3 || f155Power(g, camel) != 4 || f155Power(g, theirs) != 2 {
		t.Fatalf("mine %d, camel %d, theirs %d; want 3, 4, 2", f155Power(g, mine), f155Power(g, camel), f155Power(g, theirs))
	}
}

func TestF155NumbingJellyfishMillsTheRoll(t *testing.T) {
	g, me, opp := s709Table(t)
	for i := 0; i < 20; i++ {
		effectstest.PushLibraryTyped(opp, "Card", "Creature — Bear")
	}
	before := len(opp.Library.Cards)
	s709Give(g, me, "U", "U", "U", "U")
	effectstest.CastFromHand(t, g, s709Host("Numbing Jellyfish", "Host Creature — Jellyfish", "{3}{U}", f155Jellyfish, []string{"U"}, 2, 3), game.CastSpellParams{Strict: true})
	f155Run(t, g, me, opp.ID)
	if milled := before - len(opp.Library.Cards); milled < 1 || milled > 6 {
		t.Fatalf("milled %d cards, want a d6", milled)
	}
}

func TestF155VoraciousVacuumPutsACounter(t *testing.T) {
	g, me, opp := s709Table(t)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	s709Give(g, me, "C", "C", "C")
	effectstest.CastFromHand(t, g, s709Host("Voracious Vacuum", "Host Artifact Creature — Construct", "{3}", f155Vacuum, nil, 1, 1), game.CastSpellParams{Strict: true})
	f155Run(t, g, me, bear)
	if p := f155Power(g, bear); p != 3 {
		t.Fatalf("a +1/+1 counter on the Bear: power %d, want 3", p)
	}
}

func TestF155RhinoAugmentsOnBlock(t *testing.T) {
	g, me, opp := s709Table(t)
	camel := s709OnBattlefield(g, me.ID, f155CamelCard())
	mine := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	attacker := effectstest.B12Creature(g, opp.ID, "Raider", "Creature — Bear", 2, 2)
	rhino := s709AugmentInHand(me, "Rhino-", "Creature — Rhino", f155Rhino, "W", 1, 4)
	s709Give(g, me, "W", "W", "W", "W")
	s709Augment(t, g, me, rhino, camel)
	c := effectstest.FindBattlefieldCardForTest(g, camel)
	if c.Name != "Rhino-Shaggy Camel" || c.CurrentPower() != 4 || c.CurrentToughness() != 7 {
		t.Fatalf("combined: %q %d/%d", c.Name, c.CurrentPower(), c.CurrentToughness())
	}
	// Another creature blocking does nothing; this one blocking pumps.
	g.WithWriteLock(func() { g.EmitEvent(game.Event{Kind: game.EventBlock, CardID: mine, Target: attacker, Amount: 1}) })
	f155Run(t, g, me, uuid.Nil)
	if p := f155Power(g, mine); p != 2 {
		t.Fatalf("another creature blocked: power %d, want 2", p)
	}
	g.WithWriteLock(func() { g.EmitEvent(game.Event{Kind: game.EventBlock, CardID: camel, Target: attacker, Amount: 1}) })
	f155Run(t, g, me, uuid.Nil)
	if p := f155Power(g, mine); p != 3 {
		t.Fatalf("the combined creature blocked: power %d, want 3", p)
	}
}

func TestF155RoboAugmentsAtTheEndStepIfAnArtifactEntered(t *testing.T) {
	g, me, _ := s709Table(t)
	camel := s709OnBattlefield(g, me.ID, f155CamelCard())
	mine := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	robo := s709AugmentInHand(me, "Robo-", "Artifact Creature — Construct", f155Robo, "C", 1, 1)
	g.WithWriteLock(func() {
		for i := range me.Hand.Cards {
			if me.Hand.Cards[i].InstanceID == robo {
				me.Hand.Cards[i].Colors = nil
			}
		}
	})
	s709Give(g, me, "C", "C")
	s709Augment(t, g, me, robo, camel)
	c := effectstest.FindBattlefieldCardForTest(g, camel)
	if c.Name != "Robo-Shaggy Camel" || c.CurrentPower() != 4 || !c.IsArtifact() {
		t.Fatalf("combined: %q %d, artifact %v", c.Name, c.CurrentPower(), c.IsArtifact())
	}
	// Combining is not entering: no artifact entered, so no trigger.
	effectstest.AdvanceToEndStep(t, g)
	f155Run(t, g, me, uuid.Nil)
	if p := f155Power(g, mine); p != 2 {
		t.Fatalf("no artifact entered: power %d, want 2", p)
	}

	g2, me2, _ := s709Table(t)
	camel2 := s709OnBattlefield(g2, me2.ID, f155CamelCard())
	mine2 := effectstest.B12Creature(g2, me2.ID, "Bear", "Creature — Bear", 2, 2)
	robo2 := s709AugmentInHand(me2, "Robo-", "Artifact Creature — Construct", f155Robo, "C", 1, 1)
	s709Give(g2, me2, "C", "C")
	s709Augment(t, g2, me2, robo2, camel2)
	s709Give(g2, me2, "C")
	effectstest.CastFromHand(t, g2, game.Card{Name: "Trinket", TypeLine: "Artifact", ManaCost: "{1}"}, game.CastSpellParams{Strict: true})
	f155Run(t, g2, me2, uuid.Nil)
	effectstest.AdvanceToEndStep(t, g2)
	f155Run(t, g2, me2, uuid.Nil)
	if p := f155Power(g2, mine2); p != 3 {
		t.Fatalf("an artifact entered: power %d, want 3", p)
	}
}

func TestF155SuccessGivesLifelinkToAHostOrAugment(t *testing.T) {
	g, me, _ := s709Table(t)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	camel := s709OnBattlefield(g, me.ID, f155CamelCard())
	cast := func(target uuid.UUID) {
		s709Give(g, me, "W")
		effectstest.CastFromHand(t, g, game.Card{Name: "Success!", TypeLine: "Instant", ManaCost: "{W}", OracleID: f155Success, Colors: []string{"W"}},
			game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(target)})
		f155Run(t, g, me, uuid.Nil)
	}
	cast(bear)
	if c := effectstest.FindBattlefieldCardForTest(g, bear); c.CurrentPower() != 4 || c.CurrentToughness() != 4 || game.HasKeyword(c, "lifelink") {
		t.Fatalf("a plain creature: %d/%d lifelink %v", c.CurrentPower(), c.CurrentToughness(), game.HasKeyword(c, "lifelink"))
	}
	cast(camel)
	if c := effectstest.FindBattlefieldCardForTest(g, camel); c.CurrentPower() != 5 || !game.HasKeyword(c, "lifelink") {
		t.Fatalf("a host: %d lifelink %v", c.CurrentPower(), game.HasKeyword(c, "lifelink"))
	}

	// A combined creature has augment: it gains lifelink too.
	camel2 := s709OnBattlefield(g, me.ID, f155CamelCard())
	rhino := s709AugmentInHand(me, "Rhino-", "Creature — Rhino", f155Rhino, "W", 1, 4)
	s709Give(g, me, "W", "W", "W", "W")
	s709Augment(t, g, me, rhino, camel2)
	cast(camel2)
	if c := effectstest.FindBattlefieldCardForTest(g, camel2); !game.HasKeyword(c, "lifelink") {
		t.Fatalf("a combined creature has augment: %v", c.Keywords)
	}
}

func TestF155ReallyEpicPunch(t *testing.T) {
	cast := func(mine func(*game.Game, *game.Player) uuid.UUID) (g *game.Game, me *game.Player, m, theirs uuid.UUID) {
		g, me, opp := s709Table(t)
		m = mine(g, me)
		theirs = effectstest.B12Creature(g, opp.ID, "Raider", "Creature — Bear", 2, 3)
		s709Give(g, me, "G", "G")
		effectstest.CastFromHand(t, g, game.Card{Name: "Really Epic Punch", TypeLine: "Sorcery", ManaCost: "{1}{G}", OracleID: f155Punch, Colors: []string{"G"}},
			game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(m, theirs)})
		f155Run(t, g, me, uuid.Nil)
		return g, me, m, theirs
	}
	// A host gets +2/+2, then fights: 5 damage kills the 2/3; the host takes 2.
	g, _, m, theirs := cast(func(g *game.Game, me *game.Player) uuid.UUID { return s709OnBattlefield(g, me.ID, f155CamelCard()) })
	if c := effectstest.FindBattlefieldCardForTest(g, m); c == nil || c.CurrentPower() != 5 || c.DamageMarked != 2 {
		t.Fatalf("host: %+v", c)
	}
	if effectstest.FindBattlefieldCardForTest(g, theirs) != nil {
		t.Fatal("the opposing creature should have died")
	}
	// A plain creature gets nothing: 2 damage does not kill a 2/3, and it
	// takes 2.
	g, _, m, theirs = cast(func(g *game.Game, me *game.Player) uuid.UUID {
		return effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	})
	if effectstest.FindBattlefieldCardForTest(g, m) != nil {
		t.Fatal("the unpumped 2/2 should have died")
	}
	if c := effectstest.FindBattlefieldCardForTest(g, theirs); c == nil || c.DamageMarked != 2 {
		t.Fatalf("the opposing creature: %+v", c)
	}
}

func TestF155TeachersPetCombinesAnAugmentFromTheLibrary(t *testing.T) {
	g, me, _ := s709Table(t)
	camel := s709OnBattlefield(g, me.ID, f155CamelCard())
	pet := effectstest.PushCatalogPermanent(g, me.ID, "Teacher's Pet", "Creature — Cat Bird Scientist", f155Pet, false)
	rhino := effectstest.PushLibraryCardForTest(me, game.Card{Name: "Rhino-", TypeLine: "Creature — Rhino", OracleID: f155Rhino, Colors: []string{"W"}, Power: 1, Toughness: 4, Owner: me.ID, Controller: me.ID})
	effectstest.PushLibraryTyped(me, "Island", "Basic Land — Island")
	s709Give(g, me, "W", "W", "W")
	if err := g.ActivateCatalogAbility(me.ID, pet, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(camel)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.ResolveTopOfStack(t, g)
	if effectstest.SearchChoiceFor(g, me.ID) != nil {
		effectstest.AnswerSearchNamed(t, g, me.ID, "Rhino-")
	}
	f155Run(t, g, me, uuid.Nil)
	if effectstest.FindBattlefieldCardForTest(g, pet) != nil {
		t.Fatal("Teacher's Pet should have been sacrificed")
	}
	c := effectstest.FindBattlefieldCardForTest(g, camel)
	if c == nil || c.Name != "Rhino-Shaggy Camel" || len(c.MergedFrom) != 2 {
		t.Fatalf("combined: %+v", c)
	}
	if me.Hand.Contains(rhino) || me.Library.Contains(rhino) {
		t.Fatal("the augment card is neither in the hand nor the library")
	}
}
