package testss82v

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// schemes_gap7_f219_test.go — the scheme cards of GAP7 batch f219 (seam S7-19,
// ADR 0231, #6479), played through the real entry: the archenemy's precombat
// main phase sets the top scheme in motion (CR 904.9).

var (
	f219Hope       = effectstest.SchemeFixture{Oracle: "f24b52b8-b5e0-40b6-a058-91bb42f80f16", Name: "Every Hope Shall Vanish"}
	f219Vestige    = effectstest.SchemeFixture{Oracle: "4f7600d8-53f8-463b-82a8-bda483f0b41b", Name: "Every Last Vestige Shall Rot"}
	f219Evil       = effectstest.SchemeFixture{Oracle: "de21fc15-5b11-4a4c-86f7-0c07d8b15381", Name: "Evil Comes to Fruition"}
	f219Machine    = effectstest.SchemeFixture{Oracle: "5abf733b-9b7e-463f-a918-07b5b3ccb49e", Name: "Feed the Machine"}
	f219Awe        = effectstest.SchemeFixture{Oracle: "bf77c996-df58-45d8-bce7-6de3e4fa20da", Name: "I Bask in Your Silent Awe", Ongoing: true}
	f219Magics     = effectstest.SchemeFixture{Oracle: "f76d3e08-1697-4f64-937f-d90fe0fdb056", Name: "I Call on the Ancient Magics"}
	f219Delight    = effectstest.SchemeFixture{Oracle: "8662a9bc-346b-45be-aa23-b67f081a344b", Name: "I Delight in Your Convulsions"}
	f219KnowAll    = effectstest.SchemeFixture{Oracle: "cce855c0-9632-4338-ace6-fcdfba564b0f", Name: "I Know All, I See All", Ongoing: true}
	f219Cloneforge = effectstest.SchemeFixture{Oracle: "278f7c4e-77b4-427e-8925-511bcd7852cf", Name: "Ignite the Cloneforge!"}
	f219Maw        = effectstest.SchemeFixture{Oracle: "ca277e81-0caa-44cd-a86c-080b3b9b96cc", Name: "Into the Earthen Maw"}
)

func TestF219SchemesAreRegisteredFull(t *testing.T) {
	for _, fx := range []effectstest.SchemeFixture{f219Hope, f219Vestige, f219Evil, f219Machine, f219Awe, f219Magics,
		f219Delight, f219KnowAll, f219Cloneforge, f219Maw} {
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

func f219Opp(g *game.Game, arch *game.Player, n int) *game.Player {
	return g.Seats[(arch.Seat+n)%len(g.Seats)]
}

func f219Count(g *game.Game, name string) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Name == name {
			n++
		}
	}
	return n
}

func f219Land(g *game.Game, owner uuid.UUID, n int) {
	for range n {
		effectstest.B12Permanent(g, owner, "Plains", "Basic Land — Plains")
	}
}

func f219Cost(g *game.Game, owner uuid.UUID, name, cost string) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: "Artifact", ManaCost: cost, Owner: owner, Controller: owner,
	})
}

// --- Every Hope Shall Vanish ------------------------------------------------

func TestF219HopeDiscardsANonlandCardFromEachOpponent(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f219Hope)
	var land, spell [3]uuid.UUID
	for n := 1; n < 4; n++ {
		p := f219Opp(g, arch, n)
		land[n-1] = uuid.New()
		spell[n-1] = uuid.New()
		p.Hand.PushTop(game.Card{InstanceID: land[n-1], Name: "Hand Land", TypeLine: "Land", Owner: p.ID, Controller: p.ID})
		p.Hand.PushTop(game.Card{InstanceID: spell[n-1], Name: "Hand Spell", TypeLine: "Sorcery", ManaCost: "{1}", Owner: p.ID, Controller: p.ID})
	}
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	for range 3 {
		pick := effectstest.LatestChoiceOfKind(g, game.PendingChoiceDiscardFromHand)
		if pick == nil {
			t.Fatal("no revealed-hand pick is waiting")
		}
		var chosen uuid.UUID
		for _, id := range spell {
			if pick.FromPlayer == f219Owner(g, id) {
				chosen = id
			}
		}
		if err := g.ResolvePendingChoice(pick.ID, arch.ID, []uuid.UUID{chosen}); err != nil {
			t.Fatalf("ResolvePendingChoice: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	for n := 1; n < 4; n++ {
		p := f219Opp(g, arch, n)
		if !p.Graveyard.Contains(spell[n-1]) || p.Hand.Contains(spell[n-1]) {
			t.Errorf("seat %d did not discard the chosen card", n)
		}
		if !p.Hand.Contains(land[n-1]) {
			t.Errorf("seat %d lost their land", n)
		}
	}
}

func f219Owner(g *game.Game, id uuid.UUID) uuid.UUID {
	for _, p := range g.Seats {
		if p.Hand.Contains(id) {
			return p.ID
		}
	}
	return uuid.Nil
}

// --- Every Last Vestige Shall Rot -------------------------------------------

func TestF219VestigePutsPermanentsWithManaValueXOrLessOnTheBottom(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f219Vestige)
	opp := f219Opp(g, arch, 1)
	cheap := f219Cost(g, opp.ID, "Cheap Rock", "{1}")
	mid := f219Cost(g, opp.ID, "Mid Rock", "{2}")
	dear := f219Cost(g, opp.ID, "Dear Rock", "{4}")
	land := effectstest.B12Permanent(g, opp.ID, "Plains", "Basic Land — Plains")
	effectstest.AdvanceToMain(t, g)
	effectstest.B06AddMana(arch, "C", "C", "C")
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTargetPlayer(t, g, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerNumber(t, g, arch.ID, 2)
	effectstest.AnswerPayUnless(t, g, arch.ID, true)
	order := effectstest.PutInLibraryChoiceFor(g, opp.ID)
	if order == nil {
		t.Fatal("the owner was not asked to arrange the permanents on the bottom of their library")
	}
	if err := g.ResolvePutInLibrary(order.ID, opp.ID, order.ScryCards, nil); err != nil {
		t.Fatalf("ResolvePutInLibrary: %v", err)
	}
	for range 3 {
		effectstest.PassPriorityAroundTable(t, g)
	}
	if g.Battlefield.Contains(cheap) || g.Battlefield.Contains(mid) {
		t.Error("a permanent with mana value 2 or less stayed on the battlefield")
	}
	if !g.Battlefield.Contains(dear) || !g.Battlefield.Contains(land) {
		t.Error("a permanent that is not both nonland and mana value X or less was moved")
	}
	if !opp.Library.Contains(cheap) || !opp.Library.Contains(mid) {
		t.Error("the permanents are not in their owner's library")
	}
	if opp.Library.Cards[0].InstanceID != cheap && opp.Library.Cards[0].InstanceID != mid {
		t.Error("the permanents are not on the bottom of the library")
	}
}

// --- Evil Comes to Fruition -------------------------------------------------

func TestF219EvilMakesSevenPlants(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f219Evil)
	f219Land(g, arch.ID, 9)
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if f219Count(g, "Plant") != 7 || f219Count(g, "Elemental") != 0 {
		t.Errorf("%d Plants and %d Elementals, want 7 and 0", f219Count(g, "Plant"), f219Count(g, "Elemental"))
	}
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Plant" && (c.Power != 0 || c.Toughness != 1 || c.Controller != arch.ID) {
			t.Errorf("Plant %d/%d controlled by %v", c.Power, c.Toughness, c.Controller)
		}
	}
}

func TestF219EvilWithTenLandsMakesSevenElementalsInstead(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f219Evil)
	f219Land(g, arch.ID, 10)
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if f219Count(g, "Plant") != 0 || f219Count(g, "Elemental") != 7 {
		t.Errorf("%d Plants and %d Elementals, want 0 and 7", f219Count(g, "Plant"), f219Count(g, "Elemental"))
	}
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Elemental" && (c.Power != 3 || c.Toughness != 3 || len(c.Colors) != 1 || c.Colors[0] != "G") {
			t.Errorf("Elemental %d/%d colors %v", c.Power, c.Toughness, c.Colors)
		}
	}
}

// --- Feed the Machine -------------------------------------------------------

func f219Creatures(g *game.Game, p *game.Player, n int) []uuid.UUID {
	var ids []uuid.UUID
	for i := range n {
		ids = append(ids, effectstest.B12Creature(g, p.ID, "Bear", "Creature — Bear", 2+i, 2))
	}
	return ids
}

func f219MachineAnswer(t *testing.T, g *game.Game, arch, target *game.Player, option int) {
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

func TestF219MachineSelfSacrificesTwoCreatures(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f219Machine)
	target, other := f219Opp(g, arch, 1), f219Opp(g, arch, 2)
	mine := f219Creatures(g, target, 3)
	theirs := f219Creatures(g, other, 2)
	f219MachineAnswer(t, g, arch, target, 0)
	effectstest.AnswerChooseCards(t, g, target.ID, mine[0], mine[1])
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(mine[0]) || g.Battlefield.Contains(mine[1]) || !g.Battlefield.Contains(mine[2]) {
		t.Error("the target did not sacrifice exactly the two chosen creatures")
	}
	for _, id := range theirs {
		if !g.Battlefield.Contains(id) {
			t.Error("another opponent sacrificed on the self branch")
		}
	}
}

func TestF219MachineOthersMakesEachOtherOpponentSacrificeOne(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f219Machine)
	target, o2, o3 := f219Opp(g, arch, 1), f219Opp(g, arch, 2), f219Opp(g, arch, 3)
	mine := f219Creatures(g, target, 2)
	c2 := f219Creatures(g, o2, 2)
	c3 := f219Creatures(g, o3, 2)
	f219MachineAnswer(t, g, arch, target, 1)
	effectstest.AnswerChooseCards(t, g, o2.ID, c2[0])
	effectstest.AnswerChooseCards(t, g, o3.ID, c3[0])
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range mine {
		if !g.Battlefield.Contains(id) {
			t.Error("the target sacrificed on the others branch")
		}
	}
	if g.Battlefield.Contains(c2[0]) || g.Battlefield.Contains(c3[0]) || !g.Battlefield.Contains(c2[1]) || !g.Battlefield.Contains(c3[1]) {
		t.Error("each other opponent did not sacrifice exactly the chosen creature")
	}
}

// --- I Bask in Your Silent Awe ----------------------------------------------

func TestF219AweLimitsOpponentsToOneSpellEachTurn(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f219Awe)
	opp := f219Opp(g, arch, 1)
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	mk := func(p *game.Player, name string) uuid.UUID {
		id := uuid.New()
		p.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: "Instant", Keywords: []string{"flash"}, Owner: p.ID, Controller: p.ID})
		return id
	}
	// The archenemy is not limited.
	a1, a2 := mk(arch, "Mine One"), mk(arch, "Mine Two")
	for _, id := range []uuid.UUID{a1, a2} {
		if err := g.CastSpell(arch.ID, id, game.CastSpellParams{}); err != nil {
			t.Fatalf("the archenemy was refused: %v", err)
		}
	}
	effectstest.EndTurn(t, g)
	o1, o2 := mk(opp, "Theirs One"), mk(opp, "Theirs Two")
	if err := g.CastSpell(opp.ID, o1, game.CastSpellParams{}); err != nil {
		t.Fatalf("the first spell of the turn was refused: %v", err)
	}
	if err := g.CastSpell(opp.ID, o2, game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("an opponent cast a second spell in one turn")
	}
}

func TestF219AweIsAbandonedAtUpkeepWhenNoOpponentCast(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f219Awe)
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	for range len(g.Seats) {
		effectstest.EndTurn(t, g)
	}
	effectstest.AssertTurnOf(t, g, arch.Seat, false, "the archenemy's next turn")
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.SchemeFaceUp(g, arch, f219Awe.Oracle) {
		t.Error("the scheme stayed though no opponent cast a spell since the archenemy's last turn ended")
	}
}

func TestF219AweStaysWhenAnOpponentCastBetweenTheTurns(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f219Awe)
	opp := f219Opp(g, arch, 2)
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.EndTurn(t, g)
	effectstest.EndTurn(t, g)
	id := uuid.New()
	opp.Hand.PushTop(game.Card{InstanceID: id, Name: "Their Spell", TypeLine: "Instant", Keywords: []string{"flash"}, Owner: opp.ID, Controller: opp.ID})
	if err := g.CastSpell(opp.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("CastSpell: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.EndTurn(t, g)
	effectstest.EndTurn(t, g)
	effectstest.AssertTurnOf(t, g, arch.Seat, false, "the archenemy's next turn")
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.SchemeFaceUp(g, arch, f219Awe.Oracle) {
		t.Error("the scheme was abandoned though an opponent cast a spell since the archenemy's last turn ended")
	}
}

func TestF219AweIgnoresAnOpponentsSpellDuringTheArchenemysOwnTurn(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f219Awe)
	opp := f219Opp(g, arch, 1)
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	id := uuid.New()
	opp.Hand.PushTop(game.Card{InstanceID: id, Name: "Their Spell", TypeLine: "Instant", Keywords: []string{"flash"}, Owner: opp.ID, Controller: opp.ID})
	if err := g.CastSpell(opp.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("CastSpell: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for range len(g.Seats) {
		effectstest.EndTurn(t, g)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.SchemeFaceUp(g, arch, f219Awe.Oracle) {
		t.Error("a spell cast during the archenemy's own turn kept the scheme face up")
	}
}

// --- I Call on the Ancient Magics -------------------------------------------

func TestF219MagicsEveryoneSearchesAndShuffles(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f219Magics)
	effectstest.AdvanceToMain(t, g)
	handBefore := map[uuid.UUID]int{}
	for _, p := range g.Seats {
		handBefore[p.ID] = p.Hand.Size()
	}
	effectstest.PassPriorityAroundTable(t, g)
	for i := 0; i < 8; i++ {
		var open *game.PendingChoice
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == game.PendingChoiceSearchLibrary {
				open = c
				break
			}
		}
		if open == nil {
			break
		}
		want := 1
		if open.Chooser == arch.ID {
			want = 2
		}
		var picks []uuid.UUID
		for _, c := range g.PlayerByIDForEffect(open.Chooser).Library.Cards[:want] {
			picks = append(picks, c.InstanceID)
		}
		if err := g.ResolveSearchLibrary(open.ID, open.Chooser, picks); err != nil {
			t.Fatalf("ResolveSearchLibrary: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	for _, p := range g.Seats {
		want := handBefore[p.ID] + 1
		if p.ID == arch.ID {
			want = handBefore[p.ID] + 2
		}
		if p.Hand.Size() != want {
			t.Errorf("seat %d has %d cards in hand, want %d", p.Seat, p.Hand.Size(), want)
		}
	}
}

// --- I Delight in Your Convulsions ------------------------------------------

func TestF219DelightDrainsThreeFromEachOpponent(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f219Delight)
	g.WithWriteLock(func() { arch.Life = 20 })
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	for n := 1; n < 4; n++ {
		if got := f219Opp(g, arch, n).Life; got != 37 {
			t.Errorf("opponent %d is at %d, want 37", n, got)
		}
	}
	if arch.Life != 29 {
		t.Errorf("the archenemy is at %d, want 29 (gained 9)", arch.Life)
	}
}

// --- I Know All, I See All --------------------------------------------------

func TestF219KnowAllUntapsYourPermanentsDuringOpponentsUntapSteps(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f219KnowAll)
	rock := effectstest.B12Permanent(g, arch.ID, "Rock", "Artifact")
	theirs := effectstest.B12Permanent(g, f219Opp(g, arch, 2).ID, "Their Rock", "Artifact")
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if id := g.Battlefield.Cards[i].InstanceID; id == rock || id == theirs {
				g.Battlefield.Cards[i].Tapped = true
			}
		}
	})
	effectstest.EndTurn(t, g)
	if effectstest.IsTapped(g, rock) {
		t.Error("the archenemy's permanent stayed tapped during an opponent's untap step")
	}
	if !effectstest.IsTapped(g, theirs) {
		t.Error("an opponent's permanent untapped during another opponent's untap step")
	}
}

func TestF219KnowAllIsAbandonedAfterThreeCardsReachTheGraveyard(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f219KnowAll)
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.SchemeFaceUp(g, arch, f219KnowAll.Oracle) {
		t.Fatal("abandoned with no cards in the graveyard")
	}
	for range 3 {
		id := effectstest.SeedLibraryTop(arch, "Milled", "Sorcery", "{1}")
		g.WithWriteLock(func() { _ = g.PutIntoGraveyardForEffect(id) })
	}
	effectstest.EndTurn(t, g)
	for range len(g.Seats) - 1 {
		effectstest.EndTurn(t, g)
	}
	// Back on the archenemy's turn: three cards this turn, then the end step.
	for range 3 {
		id := effectstest.SeedLibraryTop(arch, "Milled", "Sorcery", "{1}")
		g.WithWriteLock(func() { _ = g.PutIntoGraveyardForEffect(id) })
	}
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.SchemeFaceUp(g, arch, f219KnowAll.Oracle) {
		t.Error("the scheme stayed after three cards were put into the archenemy's graveyard this turn")
	}
}

// --- Ignite the Cloneforge! -------------------------------------------------

func TestF219CloneforgeCopiesAnOpponentsPermanent(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f219Cloneforge)
	rock := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Their Wurm", TypeLine: "Creature — Wurm", Power: 5, Toughness: 5,
		Owner: f219Opp(g, arch, 1).ID, Controller: f219Opp(g, arch, 1).ID,
	})
	mine := effectstest.B12Creature(g, arch.ID, "My Wurm", "Creature — Wurm", 1, 1)
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if err := func() error {
		ch := effectstest.LatestChoiceOfKind(g, game.PendingChoicePickTarget)
		if ch == nil {
			t.Fatal("no target prompt")
		}
		if err := g.ResolvePickTarget(ch.ID, ch.Chooser, effectstest.CardRef(mine)); err == nil {
			t.Fatal("the archenemy's own permanent was a legal target")
		}
		return g.ResolvePickTarget(ch.ID, ch.Chooser, effectstest.CardRef(rock))
	}(); err != nil {
		t.Fatalf("ResolvePickTarget: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	found := false
	for _, c := range g.Battlefield.Cards {
		if c.IsToken() && c.Name == "Their Wurm" && c.Power == 5 && c.Controller == arch.ID {
			found = true
		}
	}
	if !found {
		t.Error("no token copy of the target under the archenemy's control")
	}
}

// --- Into the Earthen Maw ---------------------------------------------------

func TestF219MawExilesOneFlyerOneNonflyerAndAGraveyard(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f219Maw)
	opp := f219Opp(g, arch, 1)
	flyer := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Bird", TypeLine: "Creature — Bird", Power: 1, Toughness: 1, Keywords: []string{"flying"},
		Owner: opp.ID, Controller: opp.ID,
	})
	walker := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	other := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Other Bird", TypeLine: "Creature — Bird", Power: 1, Toughness: 1, Keywords: []string{"flying"},
		Owner: opp.ID, Controller: opp.ID,
	})
	var gy []uuid.UUID
	for range 3 {
		id := uuid.New()
		opp.Graveyard.PushTop(game.Card{InstanceID: id, Name: "Old", TypeLine: "Sorcery", Owner: opp.ID, Controller: opp.ID})
		gy = append(gy, id)
	}
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	answer := func(ref game.TargetRef, wantErr bool) {
		ch := effectstest.LatestChoiceOfKind(g, game.PendingChoicePickTarget)
		if ch == nil {
			t.Fatal("no target prompt for the next clause")
		}
		err := g.ResolvePickTarget(ch.ID, ch.Chooser, ref)
		if (err != nil) != wantErr {
			t.Fatalf("ResolvePickTarget(%v): err %v, want error %v", ref, err, wantErr)
		}
	}
	answer(effectstest.CardRef(walker), true)
	answer(effectstest.CardRef(flyer), false)
	answer(effectstest.CardRef(flyer), true)
	answer(effectstest.CardRef(walker), false)
	answer(game.TargetRef{Kind: game.TargetPlayer, ID: arch.ID}, true)
	answer(game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID}, false)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(flyer) || g.Battlefield.Contains(walker) {
		t.Error("a chosen creature survived")
	}
	if !g.Battlefield.Contains(other) {
		t.Error("an unchosen creature was exiled")
	}
	for _, id := range gy {
		if !g.Exile.Contains(id) {
			t.Errorf("graveyard card %v was not exiled", id)
		}
	}
}
