package testss82v

import (
	"reflect"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// schemes_gap7_f220_test.go — the scheme cards of GAP7 batch f220 (seam S7-19,
// ADR 0231, #6479), played through the real entry: the archenemy's precombat
// main phase sets the top scheme in motion (CR 904.9).

var (
	f220Intro    = effectstest.SchemeFixture{Oracle: "bb717898-c4eb-454d-a9a3-3651fefab21f", Name: "Introductions Are in Order"}
	f220Fire     = effectstest.SchemeFixture{Oracle: "a0e95a52-5686-4296-b9d3-349d4acf15ea", Name: "Know Naught but Fire"}
	f220Dragon   = effectstest.SchemeFixture{Oracle: "3d817987-79ee-40a9-891c-726d55df4e44", Name: "Look Skyward and Despair"}
	f220Collapse = effectstest.SchemeFixture{Oracle: "95342732-9c85-42a5-9063-539f26cf85c2", Name: "May Civilization Collapse"}
	f220Flesh    = effectstest.SchemeFixture{Oracle: "5bc91576-572c-4131-a013-70bc1eb6ab23", Name: "Mortal Flesh Is Weak"}
	f220Genius   = effectstest.SchemeFixture{Oracle: "ea35c675-a70a-4e17-be15-23fe0f32ef84", Name: "My Genius Knows No Bounds"}
	f220Horde    = effectstest.SchemeFixture{Oracle: "040e7562-239c-4186-93d1-d5f448244bab", Name: "My Undead Horde Awakens", Ongoing: true}
	f220Wish     = effectstest.SchemeFixture{Oracle: "67a28689-0a54-4139-9146-0f1eb3bddc6e", Name: "My Wish Is Your Command"}
	f220Offering = effectstest.SchemeFixture{Oracle: "041edb3a-e7f3-4118-9974-99b622d18b09", Name: "Nature Demands an Offering"}
	f220Shields  = effectstest.SchemeFixture{Oracle: "42154243-377f-4453-9d24-3c7f0e7ec550", Name: "Nature Shields Its Own", Ongoing: true}
)

func TestF220SchemesAreRegisteredFull(t *testing.T) {
	for _, fx := range []effectstest.SchemeFixture{f220Intro, f220Fire, f220Dragon, f220Collapse, f220Flesh, f220Genius,
		f220Horde, f220Wish, f220Offering, f220Shields} {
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

func f220Opp(g *game.Game, arch *game.Player, n int) *game.Player {
	return g.Seats[(arch.Seat+n)%len(g.Seats)]
}

func f220Creature(g *game.Game, owner uuid.UUID, name string) uuid.UUID {
	return effectstest.B12Creature(g, owner, name, "Creature — Bear", 2, 2)
}

// --- Introductions Are in Order ---------------------------------------------

func TestF220IntroSearchesForACreatureCard(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f220Intro)
	bear := effectstest.SeedLibraryTop(arch, "Library Bear", "Creature — Bear", "{1}{G}")
	spell := effectstest.SeedLibraryTop(arch, "Library Spell", "Sorcery", "{1}")
	effectstest.AdvanceToMain(t, g)
	effectstest.AnswerMode(t, g, effectstest.ModePickChoiceFor(g, arch.ID), arch.ID, 0)
	effectstest.PassPriorityAroundTable(t, g)
	var open *game.PendingChoice
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceSearchLibrary && c.Chooser == arch.ID {
			open = c
		}
	}
	if open == nil {
		t.Fatal("no library search opened")
	}
	if err := g.ResolveSearchLibrary(open.ID, arch.ID, []uuid.UUID{spell}); err == nil {
		t.Fatal("a noncreature card was accepted")
	}
	if err := g.ResolveSearchLibrary(open.ID, arch.ID, []uuid.UUID{bear}); err != nil {
		t.Fatalf("ResolveSearchLibrary: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !arch.Hand.Contains(bear) {
		t.Error("the creature card is not in hand")
	}
}

func TestF220IntroMayPutACreatureFromHandOntoTheBattlefield(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f220Intro)
	bear := uuid.New()
	arch.Hand.PushTop(game.Card{InstanceID: bear, Name: "Hand Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: arch.ID, Controller: arch.ID})
	sorcery := uuid.New()
	arch.Hand.PushTop(game.Card{InstanceID: sorcery, Name: "Hand Spell", TypeLine: "Sorcery", Owner: arch.ID, Controller: arch.ID})
	effectstest.AdvanceToMain(t, g)
	effectstest.AnswerMode(t, g, effectstest.ModePickChoiceFor(g, arch.ID), arch.ID, 1)
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.ChooseCardsChoiceFor(g, arch.ID)
	if pick == nil {
		t.Fatal("no choice of a creature card from hand")
	}
	if err := g.ResolveChooseCards(pick.ID, arch.ID, []uuid.UUID{sorcery}); err == nil {
		t.Fatal("a noncreature card was accepted")
	}
	effectstest.AnswerChooseCards(t, g, arch.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(bear) {
		t.Error("the creature card did not enter the battlefield")
	}
}

// --- Know Naught but Fire ---------------------------------------------------

func TestF220FireDealsDamageEqualToEachOpponentsHand(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f220Fire)
	o1, o2, o3 := f220Opp(g, arch, 1), f220Opp(g, arch, 2), f220Opp(g, arch, 3)
	o1.Hand.Cards = o1.Hand.Cards[:7]
	o2.Hand.Cards = o2.Hand.Cards[:3]
	o3.Hand.Cards = o3.Hand.Cards[:0]
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if o1.Life != 33 || o2.Life != 37 || o3.Life != 40 {
		t.Errorf("lives %d/%d/%d, want 33/37/40", o1.Life, o2.Life, o3.Life)
	}
	if arch.Life != 40 {
		t.Errorf("the archenemy took damage: %d", arch.Life)
	}
}

// --- Look Skyward and Despair -----------------------------------------------

func TestF220DragonCreatesAFlyingRedDragon(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f220Dragon)
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	found := false
	for _, c := range g.Battlefield.Cards {
		if c.IsToken() && c.Name == "Dragon" && c.Power == 5 && c.Toughness == 5 && c.Controller == arch.ID &&
			len(c.Colors) == 1 && c.Colors[0] == "R" && effectstest.HasKeywordOf(g, c.InstanceID, "flying") {
			found = true
		}
	}
	if !found {
		t.Error("no 5/5 red Dragon token with flying under the archenemy's control")
	}
}

// --- May Civilization Collapse ----------------------------------------------

func f220Lands(g *game.Game, p *game.Player, n int) []uuid.UUID {
	var ids []uuid.UUID
	for range n {
		ids = append(ids, effectstest.B12Permanent(g, p.ID, "Plains", "Basic Land — Plains"))
	}
	return ids
}

func f220CollapseAnswer(t *testing.T, g *game.Game, target *game.Player, option int) {
	t.Helper()
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTargetPlayer(t, g, target.ID)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceOptionPick, target.ID)
	if c == nil {
		t.Fatal("the target opponent was not asked to choose self or others")
	}
	if err := g.ResolveOptionPick(c.ID, target.ID, option); err != nil {
		t.Fatalf("ResolveOptionPick: %v", err)
	}
}

func TestF220CollapseSelfSacrificesTwoLands(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f220Collapse)
	target, other := f220Opp(g, arch, 1), f220Opp(g, arch, 2)
	mine := f220Lands(g, target, 3)
	theirs := f220Lands(g, other, 2)
	f220CollapseAnswer(t, g, target, 0)
	effectstest.AnswerChooseCards(t, g, target.ID, mine[0], mine[1])
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(mine[0]) || g.Battlefield.Contains(mine[1]) || !g.Battlefield.Contains(mine[2]) {
		t.Error("the target did not sacrifice exactly the two chosen lands")
	}
	for _, id := range theirs {
		if !g.Battlefield.Contains(id) {
			t.Error("another opponent sacrificed on the self branch")
		}
	}
}

func TestF220CollapseOthersMakesEachOtherOpponentSacrificeOne(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f220Collapse)
	target, o2, o3 := f220Opp(g, arch, 1), f220Opp(g, arch, 2), f220Opp(g, arch, 3)
	mine := f220Lands(g, target, 2)
	l2 := f220Lands(g, o2, 2)
	l3 := f220Lands(g, o3, 2)
	f220CollapseAnswer(t, g, target, 1)
	effectstest.AnswerChooseCards(t, g, o2.ID, l2[0])
	effectstest.AnswerChooseCards(t, g, o3.ID, l3[0])
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range mine {
		if !g.Battlefield.Contains(id) {
			t.Error("the target sacrificed on the others branch")
		}
	}
	if g.Battlefield.Contains(l2[0]) || g.Battlefield.Contains(l3[0]) || !g.Battlefield.Contains(l2[1]) || !g.Battlefield.Contains(l3[1]) {
		t.Error("each other opponent did not sacrifice exactly the chosen land")
	}
}

// --- Mortal Flesh Is Weak ---------------------------------------------------

func TestF220FleshSetsEveryOpponentsLifeToTheLowest(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f220Flesh)
	o1, o2, o3 := f220Opp(g, arch, 1), f220Opp(g, arch, 2), f220Opp(g, arch, 3)
	g.WithWriteLock(func() { o1.Life, o2.Life, o3.Life = 30, 10, 25 })
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if o1.Life != 10 || o2.Life != 10 || o3.Life != 10 {
		t.Errorf("lives %d/%d/%d, want 10 each", o1.Life, o2.Life, o3.Life)
	}
	if arch.Life != 40 {
		t.Errorf("the archenemy's life changed to %d", arch.Life)
	}
}

// --- My Genius Knows No Bounds ----------------------------------------------

func TestF220GeniusPaysXToGainLifeAndDrawCards(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f220Genius)
	g.WithWriteLock(func() { arch.Life = 20 })
	effectstest.AdvanceToMain(t, g)
	hand := arch.Hand.Size()
	effectstest.B06AddMana(arch, "C", "C", "C", "C")
	effectstest.PassPriorityAroundTable(t, g)
	pa := effectstest.AnswerNumber(t, g, arch.ID, 3)
	if pa.Max != 4 {
		t.Errorf("X prompt max %d, want 4", pa.Max)
	}
	effectstest.AnswerPayUnless(t, g, arch.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if arch.Life != 23 || arch.Hand.Size() != hand+3 {
		t.Errorf("life %d hand %d (was %d), want 23 and +3", arch.Life, arch.Hand.Size(), hand)
	}
	if arch.ManaPool.Total() != 1 {
		t.Errorf("%d mana left, want 1", arch.ManaPool.Total())
	}
}

func TestF220GeniusDeclinedDoesNothing(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f220Genius)
	g.WithWriteLock(func() { arch.Life = 20 })
	effectstest.AdvanceToMain(t, g)
	hand := arch.Hand.Size()
	effectstest.B06AddMana(arch, "C", "C")
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerNumber(t, g, arch.ID, 2)
	effectstest.AnswerPayUnless(t, g, arch.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if arch.Life != 20 || arch.Hand.Size() != hand {
		t.Errorf("life %d hand %d, want 20 and %d", arch.Life, arch.Hand.Size(), hand)
	}
}

// --- My Undead Horde Awakens ------------------------------------------------

func f220HordeSetup(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID) {
	t.Helper()
	g, arch := effectstest.NewSchemeGame(t, f220Horde)
	opp := f220Opp(g, arch, 1)
	dead := uuid.New()
	opp.Graveyard.PushTop(game.Card{InstanceID: dead, Name: "Dead Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: opp.ID, Controller: opp.ID})
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerTriggerTargets(t, g, arch.ID, dead)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerMayChoice(t, g, arch.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.BattlefieldCardFor(g, dead); c == nil || c.Controller != arch.ID {
		t.Fatal("the creature card did not enter under the archenemy's control")
	}
	return g, arch, opp, dead
}

func TestF220HordePutsAnOpponentsCreatureOntoTheBattlefieldAtYourEndStep(t *testing.T) {
	g, arch, _, _ := f220HordeSetup(t)
	if !effectstest.SchemeFaceUp(g, arch, f220Horde.Oracle) {
		t.Error("the ongoing scheme left")
	}
}

func f220NextArchenemyTurn(t *testing.T, g *game.Game, arch *game.Player) {
	t.Helper()
	for range len(g.Seats) {
		effectstest.EndTurn(t, g)
	}
	effectstest.AssertTurnOf(t, g, arch.Seat, false, "the archenemy's next turn")
	effectstest.AdvanceToMain(t, g)
}

func TestF220HordeIsAbandonedWhenThatCreatureDies(t *testing.T) {
	g, arch, _, dead := f220HordeSetup(t)
	f220NextArchenemyTurn(t, g, arch)
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(dead, game.DestroyOptions{}); err != nil {
			t.Fatalf("destroy: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if effectstest.SchemeFaceUp(g, arch, f220Horde.Oracle) {
		t.Error("the scheme stayed after the creature put onto the battlefield with it died")
	}
}

func TestF220HordeIgnoresACreatureThatLeftWithoutDying(t *testing.T) {
	g, arch, _, dead := f220HordeSetup(t)
	f220NextArchenemyTurn(t, g, arch)
	g.WithWriteLock(func() {
		if err := g.ExileCardForEffect(dead); err != nil {
			t.Fatalf("exile: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if !effectstest.SchemeFaceUp(g, arch, f220Horde.Oracle) {
		t.Error("the scheme was abandoned though the creature was exiled, not killed")
	}
}

// --- My Wish Is Your Command ------------------------------------------------

func TestF220WishCastsANoncreatureNonlandCardFromAnOpponentsHandFree(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f220Wish)
	o1, o2, o3 := f220Opp(g, arch, 1), f220Opp(g, arch, 2), f220Opp(g, arch, 3)
	rock := uuid.New()
	o1.Hand.PushTop(game.Card{InstanceID: rock, Name: "Hand Rock", TypeLine: "Artifact", ManaCost: "{4}", Owner: o1.ID, Controller: o1.ID})
	bear := uuid.New()
	o2.Hand.PushTop(game.Card{InstanceID: bear, Name: "Hand Bear", TypeLine: "Creature — Bear", ManaCost: "{1}", Power: 1, Toughness: 1, Owner: o2.ID, Controller: o2.ID})
	land := uuid.New()
	o3.Hand.PushTop(game.Card{InstanceID: land, Name: "Hand Land", TypeLine: "Land", Owner: o3.ID, Controller: o3.ID})
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	// Every opponent's hand was revealed to the archenemy.
	for _, id := range []uuid.UUID{rock, bear, land} {
		known := false
		g.ReadSnapshot(func() {
			for _, p := range g.Seats {
				for _, c := range p.Hand.Cards {
					if c.InstanceID == id && c.IsKnownTo(arch.ID) {
						known = true
					}
				}
			}
		})
		if !known {
			t.Errorf("card %v was not revealed to the archenemy", id)
		}
	}
	offer := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceResolutionCast, arch.ID)
	if offer == nil {
		t.Fatal("no free cast was offered")
	}
	for _, id := range []uuid.UUID{bear, land} {
		if err := g.CastForResolutionChoice(arch.ID, offer.ID, id, game.CastSpellParams{FromZone: "hand"}); err == nil {
			t.Fatalf("a creature or land card (%v) was offered as a cast", id)
		}
	}
	if err := g.CastForResolutionChoice(arch.ID, offer.ID, rock, game.CastSpellParams{FromZone: "hand"}); err != nil {
		t.Fatalf("CastForResolutionChoice: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.BattlefieldCardFor(g, rock)
	if c == nil {
		t.Fatal("the artifact was not cast for free from the opponent's hand")
	}
	if c.Controller != arch.ID {
		t.Error("the artifact is not controlled by the archenemy")
	}
	if g.Battlefield.Contains(bear) || g.Battlefield.Contains(land) {
		t.Error("a creature or land card was cast or played")
	}
}

// --- Nature Demands an Offering ---------------------------------------------

func TestF220OfferingTargetOpponentChoosesFourPermanentsAndOwnersShuffle(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f220Offering)
	target, other := f220Opp(g, arch, 1), f220Opp(g, arch, 2)
	mineCreature := f220Creature(g, arch.ID, "My Bear")
	var ids [4]uuid.UUID
	ids[0] = f220Creature(g, other.ID, "Other Bear")
	ids[1] = effectstest.B12Permanent(g, target.ID, "Their Rock", "Artifact")
	ids[2] = effectstest.B12Permanent(g, other.ID, "Other Aura", "Enchantment")
	ids[3] = effectstest.B12Permanent(g, target.ID, "Their Plains", "Basic Land — Plains")
	spare := f220Creature(g, target.ID, "Spare Bear")
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTargetPlayer(t, g, target.ID)
	effectstest.PassPriorityAroundTable(t, g)
	for i, id := range ids {
		pick := effectstest.ChooseCardsChoiceFor(g, target.ID)
		if pick == nil {
			t.Fatalf("choice %d was not asked of the target opponent", i)
		}
		if i == 0 {
			if err := g.ResolveChooseCards(pick.ID, target.ID, []uuid.UUID{mineCreature}); err == nil {
				t.Fatal("the archenemy's own creature was a legal choice")
			}
		}
		effectstest.AnswerChooseCards(t, g, target.ID, id)
		effectstest.PassPriorityAroundTable(t, g)
	}
	for i, id := range ids {
		if g.Battlefield.Contains(id) {
			t.Errorf("choice %d is still on the battlefield", i)
		}
	}
	if !g.Battlefield.Contains(mineCreature) || !g.Battlefield.Contains(spare) {
		t.Error("an unchosen permanent was moved")
	}
	for _, id := range []uuid.UUID{ids[1], ids[3]} {
		if !target.Library.Contains(id) {
			t.Errorf("%v is not in its owner's library", id)
		}
	}
	for _, id := range []uuid.UUID{ids[0], ids[2]} {
		if !other.Library.Contains(id) {
			t.Errorf("%v is not in its owner's library", id)
		}
	}
	shuffles := map[uuid.UUID]int{}
	for _, ev := range g.Events {
		if ev.Kind == game.EventLibraryShuffled {
			shuffles[ev.Actor]++
		}
	}
	if shuffles[target.ID] != 1 || shuffles[other.ID] != 1 || shuffles[arch.ID] != 0 {
		t.Errorf("shuffles by owner: target %d other %d archenemy %d, want 1 1 0", shuffles[target.ID], shuffles[other.ID], shuffles[arch.ID])
	}
}

// --- Nature Shields Its Own -------------------------------------------------

// f220Attack has `n` of the next player's creatures attack the archenemy, the
// archenemy declares no blockers, and the block declaration completes.
func f220Attack(t *testing.T, g *game.Game, arch *game.Player, n int) (*game.Player, []uuid.UUID) {
	t.Helper()
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.EndTurn(t, g)
	opp := g.Seats[g.Turn.ActiveSeat]
	var attackers []uuid.UUID
	for i := range n {
		attackers = append(attackers, effectstest.PushVanillaCreature(g, opp.ID, "Raider", 2+i, 2))
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	for _, id := range attackers {
		if err := g.DeclareAttacker(id, arch.ID); err != nil {
			t.Fatalf("DeclareAttacker: %v", err)
		}
	}
	effectstest.LockInAttacks(t, g)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.FinishBlocks(arch.ID); err != nil {
		t.Fatalf("FinishBlocks: %v", err)
	}
	return opp, attackers
}

func TestF220ShieldsCreatesABlockingPlantForEachUnblockedAttacker(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f220Shields)
	_, attackers := f220Attack(t, g, arch, 2)
	effectstest.PassPriorityAroundTable(t, g)
	plants := 0
	for _, c := range g.Battlefield.Cards {
		if c.IsToken() && c.Name == "Plant" && c.Controller == arch.ID && c.Power == 0 && c.Toughness == 1 {
			plants++
		}
	}
	if plants != 2 {
		t.Fatalf("%d Plants, want 2 (one per unblocked attacker)", plants)
	}
	blocked := 0
	for _, id := range attackers {
		var unblocked bool
		g.ReadSnapshot(func() { unblocked = g.UnblockedAttackerForEffect(id) })
		if !unblocked {
			blocked++
		}
	}
	if blocked != 2 {
		t.Errorf("%d attackers are blocked by a Plant, want 2", blocked)
	}
	if !effectstest.SchemeFaceUp(g, arch, f220Shields.Oracle) {
		t.Error("the scheme was abandoned with fewer than four attackers")
	}
}

func TestF220ShieldsIsAbandonedAtEndOfCombatWhenFourAttack(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f220Shields)
	f220Attack(t, g, arch, 4)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.SchemeFaceUp(g, arch, f220Shields.Oracle) {
		t.Fatal("the scheme was abandoned before the end of combat")
	}
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.SchemeFaceUp(g, arch, f220Shields.Oracle) {
		t.Error("the scheme stayed face up after four creatures attacked the archenemy")
	}
}

// A team member can't attack a teammate at an Archenemy table (ADR 0231
// slice 2b, #10028), so the attack on someone else is the archenemy's own.
func TestF220ShieldsIgnoresAttacksOnOtherPlayers(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f220Shields)
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Seats[g.Turn.ActiveSeat] != arch {
		t.Fatal("not the archenemy's turn")
	}
	victim := f220Opp(g, arch, 2)
	id := effectstest.PushVanillaCreature(g, arch.ID, "Raider", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(id, victim.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.FinishBlocks(victim.ID); err != nil {
		t.Fatalf("FinishBlocks: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, c := range g.Battlefield.Cards {
		if c.IsToken() && c.Name == "Plant" {
			t.Error("a Plant was created for an attack on someone else")
		}
	}
	_ = reflect.DeepEqual
}
