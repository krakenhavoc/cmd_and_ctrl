package testss82v

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// schemes_gap7_f214_test.go — the scheme cards of GAP7 batch f214 (seam
// S7-19, ADR 0231, #6479). Each test plays the real entry: the archenemy
// reaches their precombat main phase, whose turn-based action sets the
// scheme on top of their scheme deck in motion (CR 904.9); its abilities
// work from the command zone through the engine's own walks.

var (
	f214Drench    = effectstest.SchemeFixture{Oracle: "5dfa845f-ca71-4f82-ab30-bc78f8061192", Name: "Drench the Soil in Their Blood"}
	f214Imprison  = effectstest.SchemeFixture{Oracle: "6a1c24c1-4c6d-4bed-94e4-51321c0586ec", Name: "Imprison This Insolent Wretch", Ongoing: true}
	f214Cohort    = effectstest.SchemeFixture{Oracle: "a5610989-2ad8-48a3-a86b-38e3730d8f39", Name: "Perhaps You've Met My Cohort"}
	f214Doom      = effectstest.SchemeFixture{Oracle: "c54101eb-8c10-420d-8172-d5985f348463", Name: "Your Inescapable Doom", Ongoing: true}
	f214Premonit  = effectstest.SchemeFixture{Oracle: "3bf0b82f-6333-4083-8e27-e5c191fb3d54", Name: "A Premonition of Your Demise"}
	f214Behold    = effectstest.SchemeFixture{Oracle: "990cea79-6413-46fc-acfb-1a77638253c0", Name: "Behold the Power of Destruction"}
	f214Chaos     = effectstest.SchemeFixture{Oracle: "63de6d28-4b75-4f48-aee1-e15c355fb7b2", Name: "Chaos Is My Plaything"}
	f214Champion  = effectstest.SchemeFixture{Oracle: "f860665e-9410-4d68-ad41-c064cf209ad3", Name: "Choose Your Champion"}
	f214Demise    = effectstest.SchemeFixture{Oracle: "af7aa378-efab-47ed-91ed-c10ea9798d18", Name: "Choose Your Demise"}
	f214DarkWings = effectstest.SchemeFixture{Oracle: "0302df0a-0c8e-4b50-8c31-ae37c82a15d5", Name: "Dark Wings Bring Your Downfall", Ongoing: true}
)

func TestF214SchemesAreRegisteredFull(t *testing.T) {
	for _, fx := range []effectstest.SchemeFixture{f214Drench, f214Imprison, f214Cohort, f214Doom, f214Premonit,
		f214Behold, f214Chaos, f214Champion, f214Demise, f214DarkWings} {
		s, ok := effects.Lookup(fx.Oracle)
		if !ok {
			t.Errorf("%s is not registered", fx.Name)
			continue
		}
		if s.Name != fx.Name || s.Completeness != effects.CompletenessFull || len(s.Caveats) != 0 {
			t.Errorf("%s: name %q completeness %v caveats %v; want Full with none", fx.Name, s.Name, s.Completeness, s.Caveats)
		}
	}
}

// f214InMotion is a scheme game at the archenemy's precombat main phase,
// the scheme under test just set in motion with its "When you set this
// scheme in motion" ability waiting.
func f214InMotion(t *testing.T, fx effectstest.SchemeFixture) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g, arch := effectstest.NewSchemeGame(t, fx)
	effectstest.AdvanceToMain(t, g)
	id := effectstest.SchemeID(g, arch, fx.Oracle)
	if !effectstest.SchemeFaceUp(g, arch, fx.Oracle) {
		t.Fatalf("%s was not set in motion as the precombat main phase began", fx.Name)
	}
	return g, arch, id
}

// f214Next is the seat `n` after the archenemy in turn order.
func f214Next(g *game.Game, arch *game.Player, n int) *game.Player {
	return g.Seats[(arch.Seat+n)%len(g.Seats)]
}

func f214SetLife(g *game.Game, p *game.Player, life int) {
	g.WithWriteLock(func() { p.Life = life })
}

// --- Drench the Soil in Their Blood -----------------------------------------

func TestF214DrenchAddsACombatAndMainAndVigilance(t *testing.T) {
	g, arch, _ := f214InMotion(t, f214Drench)
	bear := effectstest.PushVanillaCreature(g, arch.ID, "Bear", 2, 2)
	theirs := effectstest.PushVanillaCreature(g, f214Next(g, arch, 1).ID, "Their Bear", 2, 2)
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if !effectstest.HasKeywordOf(g, bear, "vigilance") {
		t.Error("the archenemy's creature has no vigilance")
	}
	if effectstest.HasKeywordOf(g, theirs, "vigilance") {
		t.Error("an opponent's creature gained vigilance")
	}
	if effectstest.SchemeFaceUp(g, arch, f214Drench.Oracle) {
		t.Error("the non-ongoing scheme stayed face up once its ability resolved (CR 704.6e)")
	}
	mains, combats := 0, 0
	for i := 0; g.Turn.Step != game.StepEnd; i++ {
		if i > 40 {
			t.Fatal("never reached the end step")
		}
		next := effectstest.StepOnce(t, g)
		switch next.Step {
		case game.StepBeginCombat:
			combats++
		case game.StepPrecombatMain, game.StepPostcombatMain:
			mains++
		}
	}
	if combats != 2 || mains != 2 {
		t.Errorf("after the precombat main: %d combats and %d more main phases, want 2 and 2", combats, mains)
	}
}

// --- Imprison This Insolent Wretch ------------------------------------------

func f214Imprisoned(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID) {
	t.Helper()
	g, arch, id := f214InMotion(t, f214Imprison)
	opp := f214Next(g, arch, 1)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChosenPlayer(t, g, arch.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	c, ok := g.FaceUpSchemeForEffect(id)
	if !ok || c.ChosenPlayer != opp.ID {
		t.Fatalf("the ongoing scheme is face up %v with chosen %v, want %v", ok, c.ChosenPlayer, opp.ID)
	}
	return g, arch, opp, id
}

func TestF214ImprisonKeepsTheChosenPlayersPermanentsTapped(t *testing.T) {
	g, arch, opp, _ := f214Imprisoned(t)
	other := f214Next(g, arch, 2)
	held := effectstest.B12Permanent(g, opp.ID, "Held Rock", "Artifact")
	free := effectstest.B12Permanent(g, other.ID, "Free Rock", "Artifact")
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if id := g.Battlefield.Cards[i].InstanceID; id == held || id == free {
				g.Battlefield.Cards[i].Tapped = true
			}
		}
	})
	effectstest.EndTurn(t, g) // the chosen player's turn
	if !effectstest.IsTapped(g, held) {
		t.Error("the chosen player's permanent untapped during their untap step")
	}
	effectstest.EndTurn(t, g) // the other opponent's turn
	if effectstest.IsTapped(g, free) {
		t.Error("another player's permanent stayed tapped")
	}
}

func TestF214ImprisonIsAbandonedWhenTheChosenPlayerIsAttacked(t *testing.T) {
	g, arch, opp, id := f214Imprisoned(t)
	other := f214Next(g, arch, 2)
	a := effectstest.PushVanillaCreature(g, arch.ID, "Raider", 2, 2)
	b := effectstest.PushVanillaCreature(g, arch.ID, "Other Raider", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(b, other.ID); err != nil {
		t.Fatal(err)
	}
	if err := g.DeclareAttacker(a, opp.ID); err != nil {
		t.Fatal(err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.SchemeFaceUp(g, arch, f214Imprison.Oracle) {
		t.Fatal("attacking the chosen player did not abandon the scheme")
	}
	if effectstest.CountEvents(g, game.EventAbandonScheme) != 1 {
		t.Errorf("%d abandon events, want 1", effectstest.CountEvents(g, game.EventAbandonScheme))
	}
	if deck := arch.SchemeDeckCards(); deck[0].InstanceID != id {
		t.Error("the abandoned scheme is not on the bottom of the scheme deck")
	}
}

func TestF214ImprisonStaysWhenAnotherPlayerIsAttacked(t *testing.T) {
	g, arch, _, _ := f214Imprisoned(t)
	other := f214Next(g, arch, 2)
	a := effectstest.PushVanillaCreature(g, arch.ID, "Raider", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(a, other.ID); err != nil {
		t.Fatal(err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.SchemeFaceUp(g, arch, f214Imprison.Oracle) {
		t.Fatal("attacking another player abandoned the scheme")
	}
}

// --- Perhaps You've Met My Cohort -------------------------------------------

func TestF214CohortPutsAPlaneswalkerOntoTheBattlefield(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f214Cohort)
	pw := effectstest.PushLibraryCardForTest(arch, game.Card{Name: "Test Walker", TypeLine: "Legendary Planeswalker — Test", StartingLoyalty: 3})
	effectstest.PushLibraryCardForTest(arch, game.Card{Name: "Test Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	open := effectstest.ChkB1OpenSearch(g)
	if open == nil {
		t.Fatal("no library search opened")
	}
	if err := g.ResolveSearchLibrary(open.ID, open.Chooser, []uuid.UUID{pw}); err != nil {
		t.Fatalf("ResolveSearchLibrary: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(pw) {
		t.Fatal("the planeswalker card was not put onto the battlefield")
	}
	if c := effectstest.TmtB1Card(t, g, pw); c.Controller != arch.ID {
		t.Error("the planeswalker is not the archenemy's")
	}
}

// --- Your Inescapable Doom --------------------------------------------------

func TestF214DoomGrowsAndHitsTheHighestLifeOpponent(t *testing.T) {
	g, arch, id := f214InMotion(t, f214Doom)
	a, b, c := f214Next(g, arch, 1), f214Next(g, arch, 2), f214Next(g, arch, 3)
	f214SetLife(g, a, 30)
	f214SetLife(g, b, 45)
	f214SetLife(g, c, 20)
	archLife := arch.Life
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if !effectstest.SchemeFaceUp(g, arch, f214Doom.Oracle) {
		t.Fatal("the ongoing scheme left")
	}
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if b.Life != 44 || a.Life != 30 || c.Life != 20 || arch.Life != archLife {
		t.Fatalf("lives %d/%d/%d archenemy %d; want only the 45-life opponent dealt 1", a.Life, b.Life, c.Life, arch.Life)
	}
	if s, _ := g.FaceUpSchemeForEffect(id); s.Counters["doom"] != 1 {
		t.Errorf("%d doom counters, want 1", s.Counters["doom"])
	}
	// The next end step of the archenemy: two counters, two damage.
	for range g.Seats {
		effectstest.EndTurn(t, g)
	}
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if b.Life != 42 {
		t.Errorf("the second end step left the opponent at %d, want 42 (two doom counters)", b.Life)
	}
}

func TestF214DoomTieIsTheArchenemysChoice(t *testing.T) {
	g, arch, _ := f214InMotion(t, f214Doom)
	a, b, c := f214Next(g, arch, 1), f214Next(g, arch, 2), f214Next(g, arch, 3)
	f214SetLife(g, a, 40)
	f214SetLife(g, b, 40)
	f214SetLife(g, c, 10)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChosenPlayer(t, g, arch.ID, b.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if a.Life != 40 || b.Life != 39 {
		t.Errorf("lives %d/%d, want the chosen tied opponent dealt 1", a.Life, b.Life)
	}
}

// --- A Premonition of Your Demise -------------------------------------------

func TestF214PremonitionDrawsTwoAndBlastsForTheirManaValue(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f214Premonit)
	opp := f214Next(g, arch, 1)
	land := effectstest.SeedLibraryTop(arch, "Top Land", "Land", "")
	spell := effectstest.SeedLibraryTop(arch, "Top Spell", "Sorcery", "{2}{R}")
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if !arch.Hand.Contains(land) || !arch.Hand.Contains(spell) {
		t.Fatal("the two revealed cards are not in the archenemy's hand")
	}
	effectstest.AnswerPickTargetPlayer(t, g, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != 37 {
		t.Errorf("the target is at %d, want 37 (total mana value 3)", opp.Life)
	}
}

func TestF214PremonitionWithOnlyLandsTriggersNothing(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f214Premonit)
	a := effectstest.SeedLibraryTop(arch, "Land A", "Land", "")
	b := effectstest.SeedLibraryTop(arch, "Land B", "Land", "")
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if !arch.Hand.Contains(a) || !arch.Hand.Contains(b) {
		t.Fatal("the lands are not in hand")
	}
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoicePickTarget {
			t.Fatal("a reveal of lands only asked for a damage target")
		}
	}
	if !effectstest.StackFullyEmpty(g) {
		t.Error("something is left on the stack")
	}
}

// --- Behold the Power of Destruction ----------------------------------------

func TestF214BeholdDestroysTheTargetOpponentsNonlandPermanents(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f214Behold)
	opp, other := f214Next(g, arch, 1), f214Next(g, arch, 2)
	rock := effectstest.B12Permanent(g, opp.ID, "Rock", "Artifact")
	bear := effectstest.PushVanillaCreature(g, opp.ID, "Bear", 2, 2)
	land := effectstest.B12Permanent(g, opp.ID, "Plains", "Basic Land — Plains")
	safe := effectstest.PushVanillaCreature(g, other.ID, "Safe Bear", 2, 2)
	mine := effectstest.PushVanillaCreature(g, arch.ID, "My Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTargetPlayer(t, g, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(rock) || g.Battlefield.Contains(bear) {
		t.Error("the target opponent's nonland permanents survived")
	}
	for _, id := range []uuid.UUID{land, safe, mine} {
		if !g.Battlefield.Contains(id) {
			t.Errorf("%v was destroyed; only the target's nonland permanents are", id)
		}
	}
}

// --- Chaos Is My Plaything --------------------------------------------------

func TestF214ChaosExilesOnePerOpponentThenEachPlayerRevealsAPermanent(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f214Chaos)
	var targets, found, skipped []uuid.UUID
	for n := 1; n < len(g.Seats); n++ {
		p := f214Next(g, arch, n)
		targets = append(targets, effectstest.B12Permanent(g, p.ID, "Rock", "Artifact"))
	}
	for n := 0; n < len(g.Seats); n++ {
		p := f214Next(g, arch, n)
		found = append(found, effectstest.SeedLibraryTop(p, "Found Bear", "Creature — Bear", "{1}{G}"))
		skipped = append(skipped, effectstest.SeedLibraryTop(p, "Skipped Bolt", "Instant", "{R}"))
	}
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range targets {
		effectstest.PickCard(t, g, arch.ID, id)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range targets {
		if effectstest.ZoneOf(g, id) != game.ZoneExile {
			t.Errorf("an opponent's targeted permanent is in %v, want exile", effectstest.ZoneOf(g, id))
		}
	}
	for n, id := range found {
		c, ok := effectstest.BattlefieldCard(g, id)
		if !ok {
			t.Errorf("seat +%d's revealed permanent card is not on the battlefield", n)
			continue
		}
		if c.Controller != f214Next(g, arch, n).ID {
			t.Errorf("seat +%d's permanent entered under %v, want its owner", n, c.Controller)
		}
	}
	for n, id := range skipped {
		lib := f214Next(g, arch, n).Library.Cards
		if len(lib) == 0 || lib[0].InstanceID != id {
			t.Errorf("seat +%d's skipped card is not on the bottom of their library", n)
		}
	}
}

// --- Choose Your Champion ---------------------------------------------------

func TestF214ChampionLetsOnlyTheArchenemyAndTheChosenPlayerAct(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f214Champion)
	target, chosen, left := f214Next(g, arch, 1), f214Next(g, arch, 2), f214Next(g, arch, 3)
	raider := effectstest.PushVanillaCreature(g, target.ID, "Raider", 2, 2)
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTargetPlayer(t, g, target.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChosenPlayer(t, g, target.ID, chosen.ID)
	effectstest.PassPriorityAroundTable(t, g)

	effectstest.EndTurn(t, g) // the targeted opponent's turn: not chosen
	if g.Turn.ActiveSeat != target.Seat {
		t.Fatalf("not the targeted opponent's turn")
	}
	spell := uuid.New()
	g.WithWriteLock(func() {
		target.Hand.PushTop(game.Card{InstanceID: spell, Name: "Free Spell", TypeLine: "Sorcery", Owner: target.ID, Controller: target.ID})
	})
	effectstest.AdvanceToMain(t, g)
	effectstest.AssertCantCast(t, g.CastSpell(target.ID, spell, game.CastSpellParams{}), "Choose Your Champion")
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	for _, def := range []uuid.UUID{arch.ID, chosen.ID, left.ID} {
		if err := g.DeclareAttacker(raider, def); err == nil {
			t.Fatalf("a player other than the archenemy and the chosen one attacked %v", def)
		} else if !errors.Is(err, game.ErrIllegalAttackTarget) {
			t.Fatalf("refusal %v, want an illegal attack target", err)
		}
	}

	// It lasts until the archenemy's next turn.
	for g.Turn.ActiveSeat != arch.Seat {
		effectstest.EndTurn(t, g)
	}
	for _, p := range []*game.Player{target, left} {
		for _, s := range p.Statics {
			if s.Label == "Choose Your Champion" {
				t.Errorf("a restriction on seat %d outlived the archenemy's next turn", p.Seat)
			}
		}
	}
}

// --- Choose Your Demise -----------------------------------------------------

func TestF214DemiseOpponentPicksAPileTheRestGoToTheBottom(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f214Demise)
	opp := f214Next(g, arch, 1)
	var top []uuid.UUID
	for _, name := range []string{"Four", "Three", "Two", "One"} {
		top = append([]uuid.UUID{effectstest.SeedLibraryTop(arch, name, "Sorcery", "{1}")}, top...)
	}
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChoosePlayer(t, g, arch.ID, opp)
	split := effectstest.LatestRevealPickFor(g, arch.ID)
	if split == nil || len(split.ChooseCards) != 4 {
		t.Fatalf("the archenemy separates the four they looked at: %+v", split)
	}
	if err := g.ResolveRevealPick(split.ID, arch.ID, top[:1]); err != nil {
		t.Fatal(err)
	}
	effectstest.AnswerOptionPick(t, g, opp.ID, 1) // the face-down pile
	order := effectstest.PutInLibraryChoiceFor(g, arch.ID)
	if order == nil {
		t.Fatal("the archenemy is not asked to order the rest on the bottom")
	}
	if err := g.ResolvePutInLibrary(order.ID, arch.ID, []uuid.UUID{top[3], top[1], top[2]}, nil); err != nil {
		t.Fatalf("ResolvePutInLibrary: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !arch.Hand.Contains(top[0]) {
		t.Error("the pile the opponent chose is not in the archenemy's hand")
	}

	lib := arch.Library.Cards
	for _, id := range top[1:] {
		at := -1
		for i := range lib {
			if lib[i].InstanceID == id {
				at = i
			}
		}
		if at < 0 || at > 2 {
			t.Errorf("an unchosen card is at library index %d, want among the bottom three", at)
		}
	}
	if arch.Graveyard.Size() != 0 {
		t.Error("a card went to the graveyard")
	}
}

// --- Dark Wings Bring Your Downfall -----------------------------------------

func TestF214DarkWingsMakesAnAttackingDemonEachAttack(t *testing.T) {
	g, arch, _ := f214InMotion(t, f214DarkWings)
	opp := f214Next(g, arch, 1)
	a := effectstest.PushVanillaCreature(g, arch.ID, "Raider", 2, 2)
	b := effectstest.PushVanillaCreature(g, arch.ID, "Raider Two", 2, 2)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.DeclareAttack(t, g, opp.ID, a, b)
	effectstest.PassAndSettleAttackSplit(t, g, arch.ID)
	demons := 0
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Demon" && c.Controller == arch.ID {
			demons++
			if !c.Tapped || c.AttackingTarget == uuid.Nil || c.Power != 5 || !effectstest.HasKeywordOf(g, c.InstanceID, "flying") {
				t.Errorf("the Demon is tapped=%v attacking=%v %d/%d; want a tapped, attacking 5/5 flyer", c.Tapped, c.AttackingTarget, c.Power, c.Toughness)
			}
		}
	}
	if demons != 1 {
		t.Errorf("%d Demons for one attack with two creatures, want 1", demons)
	}
}

func TestF214DarkWingsIsAbandonedOnceTwoOfYourCreaturesDied(t *testing.T) {
	g, arch, _ := f214InMotion(t, f214DarkWings)
	effectstest.PassPriorityAroundTable(t, g)
	a := effectstest.PushVanillaCreature(g, arch.ID, "Doomed One", 2, 2)
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.SchemeFaceUp(g, arch, f214DarkWings.Oracle) {
		t.Fatal("abandoned with no creature dead")
	}
	effectstest.EndTurn(t, g)
	b := effectstest.PushVanillaCreature(g, arch.ID, "Doomed Two", 2, 2)
	g.WithWriteLock(func() {
		for _, id := range []uuid.UUID{a, b} {
			_ = g.DestroyPermanentForEffect(id)
		}
	})
	g.RunStateChecksForTest()
	// Another player's end step counts too ("each end step").
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.SchemeFaceUp(g, arch, f214DarkWings.Oracle) {
		t.Fatal("two of the archenemy's creatures died and the scheme was not abandoned")
	}
}
