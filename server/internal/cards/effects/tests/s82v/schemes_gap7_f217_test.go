package testss82v

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// schemes_gap7_f217_test.go — the scheme cards of GAP7 batch f217 (seam
// S7-19, ADR 0231, #6479). Each test plays the real entry: the archenemy's
// precombat main phase sets the top scheme in motion (CR 904.9).

var (
	f217Reality = effectstest.SchemeFixture{Oracle: "88255a71-35a0-43d4-93a2-51d4530a0f2b", Name: "Reality Is Mine to Control", Ongoing: true}
	f217Rot     = effectstest.SchemeFixture{Oracle: "8f47c236-46b6-47cb-9ea9-7adfef8fd8ce", Name: "Rot Like the Scum You Are"}
	f217Running = effectstest.SchemeFixture{Oracle: "a1c77622-79eb-4643-a568-7b2b1e9b6397", Name: "Running Is Useless"}
	f217Time    = effectstest.SchemeFixture{Oracle: "d899b1a6-8c85-4996-a4c3-13f939afa955", Name: "Time Bends to My Will"}
	f217Learn   = effectstest.SchemeFixture{Oracle: "7919049b-2e4d-4a00-9754-52eff40575a7", Name: "When Will You Learn?"}
	f217Mercy   = effectstest.SchemeFixture{Oracle: "651cd400-e831-4cc1-926d-1e38c81649ce", Name: "You Are Unworthy of Mercy"}
	f217Hide    = effectstest.SchemeFixture{Oracle: "25ae7899-38d7-4ec4-8686-77c9c078b219", Name: "You Cannot Hide from Me", Ongoing: true}
	f217Amuse   = effectstest.SchemeFixture{Oracle: "def8c0a9-ccf9-46e6-9027-6c841a0e146a", Name: "You Exist Only to Amuse"}
	f217Live    = effectstest.SchemeFixture{Oracle: "69f04874-a3ab-4cc9-a685-01168d58ea06", Name: "You Live Only Because I Will It"}
	f217Suffer  = effectstest.SchemeFixture{Oracle: "802fb9dc-781c-4401-9d4e-b091adca8904", Name: "You Will Know True Suffering"}
)

func TestF217SchemesAreRegisteredFull(t *testing.T) {
	for _, fx := range []effectstest.SchemeFixture{f217Reality, f217Rot, f217Running, f217Time, f217Learn,
		f217Mercy, f217Hide, f217Amuse, f217Live, f217Suffer} {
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

func f217Game(t *testing.T, fx effectstest.SchemeFixture) (*game.Game, *game.Player) {
	t.Helper()
	g, arch := effectstest.NewSchemeGame(t, fx)
	return g, arch
}

func f217Opp(g *game.Game, arch *game.Player, n int) *game.Player {
	return g.Seats[(arch.Seat+n)%len(g.Seats)]
}

func f217Land(g *game.Game, owner uuid.UUID, n int) {
	for range n {
		effectstest.B12Permanent(g, owner, "Plains", "Basic Land — Plains")
	}
}

func f217Creature(g *game.Game, owner uuid.UUID, name, cost string, p, tough int) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: "Creature — Bear", ManaCost: cost,
		Power: p, Toughness: tough, Owner: owner, Controller: owner,
	})
}

func f217Count(g *game.Game, name string) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Name == name {
			n++
		}
	}
	return n
}

// --- Reality Is Mine to Control ---------------------------------------------

func TestF217RealityAbandonsToCopyTheSpell(t *testing.T) {
	g, arch := f217Game(t, f217Reality)
	effectstest.AdvanceToMain(t, g)
	if !effectstest.SchemeFaceUp(g, arch, f217Reality.Oracle) {
		t.Fatal("the ongoing scheme is not face up")
	}
	effectstest.CastFromHand(t, g, game.Card{Name: "Test Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2}, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerMayChoice(t, g, arch.ID, true)
	effectstest.AnswerOpenOrderingIfAny(t, g, arch.ID)
	for range 6 {
		effectstest.PassPriorityAroundTable(t, g)
	}
	g.RunStateChecksForTest()
	if n := f217Count(g, "Test Bear"); n != 2 {
		t.Errorf("%d Test Bears on the battlefield, want 2 (the spell and its token copy)", n)
	}
	if effectstest.SchemeFaceUp(g, arch, f217Reality.Oracle) {
		t.Error("the scheme was not abandoned")
	}
}

func TestF217RealityDeclinedKeepsTheSchemeAndMakesNoCopy(t *testing.T) {
	g, arch := f217Game(t, f217Reality)
	effectstest.AdvanceToMain(t, g)
	effectstest.CastFromHand(t, g, game.Card{Name: "Test Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2}, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerMayChoice(t, g, arch.ID, false)
	for range 6 {
		effectstest.PassPriorityAroundTable(t, g)
	}
	if n := f217Count(g, "Test Bear"); n != 1 {
		t.Errorf("%d Test Bears, want 1", n)
	}
	if !effectstest.SchemeFaceUp(g, arch, f217Reality.Oracle) {
		t.Error("declining abandoned the scheme")
	}
}

// --- Rot Like the Scum You Are ----------------------------------------------

func TestF217RotMakesAnOozeWithACounterPerOpponentLand(t *testing.T) {
	g, arch := f217Game(t, f217Rot)
	f217Land(g, arch.ID, 2) // the archenemy's own lands are not counted
	f217Land(g, f217Opp(g, arch, 1).ID, 3)
	f217Land(g, f217Opp(g, arch, 3).ID, 1)
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	var ooze *game.Card
	for i := range g.Battlefield.Cards {
		if c := g.Battlefield.Cards[i]; c.IsToken() && c.Name == "Ooze" {
			ooze = &g.Battlefield.Cards[i]
		}
	}
	if ooze == nil {
		t.Fatal("no Ooze token")
	}
	if p := effectstest.PowerOf(t, g, ooze.InstanceID); p != 6 {
		t.Errorf("Ooze power %d, want 6 (2/2 with four +1/+1 counters)", p)
	}
	if ooze.Controller != arch.ID {
		t.Error("the Ooze is not the archenemy's")
	}
}

// --- Running Is Useless -----------------------------------------------------

func TestF217RunningDestroysChosenCreaturesWithDifferentManaValues(t *testing.T) {
	g, arch := f217Game(t, f217Running)
	opp := f217Opp(g, arch, 1)
	a := f217Creature(g, opp.ID, "One", "{1}", 2, 2)
	b := f217Creature(g, f217Opp(g, arch, 2).ID, "Two", "{1}{G}", 2, 2)
	c := f217Creature(g, opp.ID, "Also Two", "{2}{G}", 2, 2)
	c = f217Creature(g, arch.ID, "Three", "{2}{G}{G}", 2, 2)
	mv2 := f217Creature(g, opp.ID, "Two Again", "{1}{U}", 2, 2)
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.ChooseCardsChoiceFor(g, arch.ID)
	if pick == nil {
		t.Fatal("no choose-cards prompt")
	}
	if err := g.ResolveChooseCards(pick.ID, arch.ID, []uuid.UUID{b, mv2}); err == nil {
		t.Fatal("two creatures with the same mana value were accepted")
	}
	if err := g.ResolveChooseCards(pick.ID, arch.ID, []uuid.UUID{a, b, c}); err != nil {
		t.Fatalf("a set of different mana values was refused: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	for _, id := range []uuid.UUID{a, b, c} {
		if g.Battlefield.Contains(id) {
			t.Errorf("%v survived", id)
		}
	}
	if !g.Battlefield.Contains(mv2) {
		t.Error("a creature that was not chosen was destroyed")
	}
}

func TestF217RunningChoosingNoneDestroysNothing(t *testing.T) {
	g, arch := f217Game(t, f217Running)
	a := f217Creature(g, f217Opp(g, arch, 1).ID, "One", "{1}", 2, 2)
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, arch.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(a) {
		t.Error("a creature was destroyed though none was chosen")
	}
}

// --- Time Bends to My Will --------------------------------------------------

func TestF217TimeBendsTakesAnExtraTurnWithoutUntapping(t *testing.T) {
	g, arch := f217Game(t, f217Time)
	land := effectstest.B12Permanent(g, arch.ID, "Plains", "Basic Land — Plains")
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == land {
				g.Battlefield.Cards[i].Tapped = true
			}
		}
	})
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.EndTurn(t, g)
	effectstest.AssertTurnOf(t, g, arch.Seat, true, "the extra turn")
	if g.Turn.Step != game.StepUpkeep {
		t.Errorf("the extra turn starts in %q, want upkeep (untap skipped)", g.Turn.Step)
	}
	if !effectstest.IsTapped(g, land) {
		t.Error("the land untapped in the extra turn")
	}
}

// --- When Will You Learn? ---------------------------------------------------

func TestF217LearnExilesEachOpponentsTopCardAndCastsThemFree(t *testing.T) {
	g, arch := f217Game(t, f217Learn)
	o1, o2, o3 := f217Opp(g, arch, 1), f217Opp(g, arch, 2), f217Opp(g, arch, 3)
	mine := effectstest.SeedLibraryTop(arch, "My Top", "Creature — Bear", "{1}{G}")
	bear := effectstest.SeedLibraryTop(o1, "Free Bear", "Creature — Bear", "{4}{G}")
	land := effectstest.SeedLibraryTop(o2, "Top Land", "Land", "")
	other := effectstest.SeedLibraryTop(o3, "Other Bear", "Creature — Bear", "{3}{R}")
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{bear, land, other} {
		if !g.Exile.Contains(id) {
			t.Fatalf("%v was not exiled", id)
		}
	}
	if g.Exile.Contains(mine) {
		t.Error("the archenemy's own library was exiled from")
	}
	effectstest.AnswerMayCastPrompt(t, g, arch.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerMayCastPrompt(t, g, arch.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(bear) && !g.Battlefield.Contains(other) {
		t.Fatal("neither exiled creature was cast for free")
	}
	if !g.Exile.Contains(land) {
		t.Error("the exiled land left exile")
	}
}

// --- You Are Unworthy of Mercy ----------------------------------------------

func TestF217MercyEachOpponentSacrificesOneNonlandPermanent(t *testing.T) {
	g, arch := f217Game(t, f217Mercy)
	f217Land(g, arch.ID, 2)
	var all [][]uuid.UUID
	for n := 1; n < 4; n++ {
		p := f217Opp(g, arch, n)
		land := effectstest.B12Permanent(g, p.ID, "Plains", "Basic Land — Plains")
		a := f217Creature(g, p.ID, "Bear A", "{1}", 2, 2)
		b := f217Creature(g, p.ID, "Bear B", "{1}", 2, 2)
		all = append(all, []uuid.UUID{land, a, b})
	}
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	for n := 1; n < 4; n++ {
		effectstest.AnswerChooseCards(t, g, f217Opp(g, arch, n).ID, all[n-1][1])
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, ids := range all {
		if g.Battlefield.Contains(ids[1]) || !g.Battlefield.Contains(ids[0]) || !g.Battlefield.Contains(ids[2]) {
			t.Errorf("an opponent did not sacrifice exactly the chosen nonland permanent: %v", ids)
		}
	}
}

func TestF217MercyWithSixLandsEachOpponentSacrificesThree(t *testing.T) {
	g, arch := f217Game(t, f217Mercy)
	f217Land(g, arch.ID, 6)
	var all [][]uuid.UUID
	for n := 1; n < 4; n++ {
		p := f217Opp(g, arch, n)
		var ids []uuid.UUID
		for i := range 4 {
			ids = append(ids, f217Creature(g, p.ID, "Bear", "{1}", 2+i, 2))
		}
		all = append(all, ids)
	}
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	for n := 1; n < 4; n++ {
		effectstest.AnswerChooseCards(t, g, f217Opp(g, arch, n).ID, all[n-1][:3]...)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, ids := range all {
		if g.Battlefield.Contains(ids[0]) || g.Battlefield.Contains(ids[1]) || g.Battlefield.Contains(ids[2]) || !g.Battlefield.Contains(ids[3]) {
			t.Errorf("an opponent did not sacrifice exactly three: %v", ids)
		}
	}
}

// --- You Cannot Hide from Me ------------------------------------------------

func TestF217HidePumpsAtBeginningOfCombat(t *testing.T) {
	g, arch := f217Game(t, f217Hide)
	bear := effectstest.SeedBear(g, arch.ID)
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.AnswerTriggerTargets(t, g, arch.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.PowerOf(t, g, bear); p != 4 {
		t.Errorf("power %d, want 4", p)
	}
	if !effectstest.HasKeywordOf(g, bear, "vigilance") {
		t.Error("no vigilance")
	}
	effectstest.AssertRestrictions(t, g, bear, game.CantBeBlocked)
}

func TestF217HideIsAbandonedAtAnOpponentsEndStepBelowHalfLife(t *testing.T) {
	g, arch := f217Game(t, f217Hide)
	opp := f217Opp(g, arch, 1)
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() { opp.Life = 20 })
	effectstest.EndTurn(t, g)
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.SchemeFaceUp(g, arch, f217Hide.Oracle) {
		t.Fatal("abandoned with the opponent at exactly half their starting life")
	}
	g.WithWriteLock(func() { opp.Life = 19 })
	effectstest.EndTurn(t, g)
	effectstest.EndTurn(t, g)
	effectstest.EndTurn(t, g)
	// back around to the archenemy, then the opponent whose life is 19
	effectstest.EndTurn(t, g)
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.SchemeFaceUp(g, arch, f217Hide.Oracle) {
		t.Error("the scheme stayed with an opponent below half their starting life")
	}
}

// --- You Exist Only to Amuse ------------------------------------------------

func TestF217AmuseDevilsMode(t *testing.T) {
	g, arch := f217Game(t, f217Amuse)
	f217Land(g, arch.ID, 5)
	effectstest.AdvanceToMain(t, g)
	pick := effectstest.ModePickChoiceFor(g, arch.ID)
	if pick == nil {
		t.Fatal("no mode pick")
	}
	if err := g.ResolveModePick(pick.ID, arch.ID, []int{0, 1}); err == nil {
		t.Fatal("both modes were allowed with five lands")
	}
	effectstest.AnswerMode(t, g, pick, arch.ID, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if n := f217Count(g, "Devil"); n != 3 {
		t.Errorf("%d Devils, want 3", n)
	}
}

func TestF217AmuseShrinksOpponentCreaturesUntilYourNextTurn(t *testing.T) {
	g, arch := f217Game(t, f217Amuse)
	theirs := f217Creature(g, f217Opp(g, arch, 1).ID, "Big", "{4}", 5, 5)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == theirs {
				g.Battlefield.Cards[i].Keywords = append(g.Battlefield.Cards[i].Keywords, "flying")
			}
		}
	})
	mine := effectstest.SeedBear(g, arch.ID)
	effectstest.AdvanceToMain(t, g)
	effectstest.AnswerMode(t, g, effectstest.ModePickChoiceFor(g, arch.ID), arch.ID, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.PowerOf(t, g, theirs); p != 1 {
		t.Errorf("opponent's creature power %d, want 1", p)
	}
	if effectstest.HasKeywordOf(g, theirs, "flying") {
		t.Error("the opponent's creature kept flying")
	}
	if p := effectstest.PowerOf(t, g, mine); p != 2 {
		t.Errorf("the archenemy's creature changed: power %d", p)
	}
	for range len(g.Seats) {
		effectstest.EndTurn(t, g)
	}
	if p := effectstest.PowerOf(t, g, theirs); p != 5 {
		t.Errorf("after the archenemy's next turn began the creature is %d power, want 5", p)
	}
}

func TestF217AmuseWithSixLandsDoesBoth(t *testing.T) {
	g, arch := f217Game(t, f217Amuse)
	f217Land(g, arch.ID, 6)
	theirs := f217Creature(g, f217Opp(g, arch, 1).ID, "Big", "{4}", 5, 5)
	effectstest.AdvanceToMain(t, g)
	pick := effectstest.ModePickChoiceFor(g, arch.ID)
	if err := g.ResolveModePick(pick.ID, arch.ID, []int{0}); err == nil {
		t.Fatal("one mode was allowed with six lands")
	}
	if err := g.ResolveModePick(pick.ID, arch.ID, []int{0, 1}); err != nil {
		t.Fatalf("both modes refused: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := f217Count(g, "Devil"); n != 3 {
		t.Errorf("%d Devils, want 3", n)
	}
	if p := effectstest.PowerOf(t, g, theirs); p != 1 {
		t.Errorf("opponent's creature power %d, want 1", p)
	}
}

// --- You Live Only Because I Will It ----------------------------------------

func TestF217LiveRedistributesLifeTotals(t *testing.T) {
	g, arch := f217Game(t, f217Live)
	g.WithWriteLock(func() {
		for i, life := range []int{5, 40, 20, 10} {
			g.Seats[i].Life = life
		}
	})
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceRedistributeLife, arch.ID)
	if c == nil {
		t.Fatal("no redistribute_life prompt for the archenemy")
	}
	if err := g.ResolveRedistributeLife(c.ID, arch.ID, []uuid.UUID{g.Seats[1].ID, g.Seats[0].ID, g.Seats[2].ID, g.Seats[3].ID}); err != nil {
		t.Fatalf("redistribute: %v", err)
	}
	var got [4]int
	g.ReadSnapshot(func() {
		for i, p := range g.Seats {
			got[i] = p.Life
		}
	})
	if want := [4]int{40, 5, 20, 10}; got != want {
		t.Errorf("life totals %v, want %v", got, want)
	}
}

// --- You Will Know True Suffering -------------------------------------------

func TestF217SufferDamagesNoncommanderCreaturesByYourCommandersManaValue(t *testing.T) {
	g, arch := f217Game(t, f217Suffer)
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "My Commander", TypeLine: "Legendary Creature — Bear", ManaCost: "{2}{G}",
		Power: 4, Toughness: 4, Owner: arch.ID, Controller: arch.ID, IsCommander: true,
	})
	opp := f217Opp(g, arch, 1)
	small := f217Creature(g, opp.ID, "Small", "{1}", 2, 3)
	big := f217Creature(g, opp.ID, "Big", "{4}", 2, 4)
	theirCmd := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Their Commander", TypeLine: "Legendary Creature — Bear", ManaCost: "{1}",
		Power: 2, Toughness: 3, Owner: opp.ID, Controller: opp.ID, IsCommander: true,
	})
	mine := f217Creature(g, arch.ID, "Mine", "{1}", 2, 3)
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if g.Battlefield.Contains(small) {
		t.Error("a noncommander opposing creature survived 3 damage on 3 toughness")
	}
	for name, id := range map[string]uuid.UUID{"the 4-toughness creature": big, "the opposing commander": theirCmd, "the archenemy's creature": mine} {
		if !g.Battlefield.Contains(id) {
			t.Errorf("%s died", name)
		}
	}
}

func TestF217SufferWithNoCommanderDealsNothing(t *testing.T) {
	g, arch := f217Game(t, f217Suffer)
	small := f217Creature(g, f217Opp(g, arch, 1).ID, "Small", "{1}", 2, 1)
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if !g.Battlefield.Contains(small) {
		t.Error("damage was dealt with no commander")
	}
}
