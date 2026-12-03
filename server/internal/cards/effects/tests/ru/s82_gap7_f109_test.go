package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f109_test.go — GAP7 batch f109 (#6479): seek cards from the
// Alchemy sets Innistrad and Murders at Karlov Manor. Each test plays the
// real catalog entry through the real cast, activation and trigger paths.

const (
	f109Wrangler   = "38d924b8-5910-412f-898d-b06f4a513ca2"
	f109Inquisitor = "203fcca2-943c-4ea1-a5e0-88b42c24ae6d"
	f109Denial     = "ea8a552d-c325-46ed-ae9b-f7f58a39e56a"
	f109Collector  = "294f4c23-d046-4f9d-81ad-446a9b09d75b"
	f109Settle     = "5e577d02-7a58-4cdf-b155-8f0441c0ae09"
	f109Axe        = "379f6017-b891-4ab0-9c37-fd1ceeafcacf"
	f109Conversion = "071fc287-c492-469c-8146-0570565231f2"
	f109Observer   = "1532315b-dc7d-4fc5-ae86-e96ff6a02d5f"
	f109Sphinx     = "6632d9d2-10fb-48af-a58f-4e724b6fd0c3"
	f109Instructor = "f1405552-b39c-4460-9563-b9f14ee483e0"
)

func TestF109EveryBuiltCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f109Wrangler: "Hollowhenge Wrangler", f109Denial: "Kindred Denial", f109Collector: "Obsessive Collector",
		f109Settle: "Settle the Wilds", f109Axe: "Soulstealer Axe", f109Sphinx: "Excogitator Sphinx",
		f109Inquisitor: "Inquisitor Captain", f109Instructor: "Sleuth Instructor",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

func f109Card(name, typeLine, cost string) game.Card {
	return game.Card{Name: name, TypeLine: typeLine, ManaCost: cost}
}

func f109MV(n int) game.Card {
	cost := "{" + string(rune('0'+n)) + "}"
	return game.Card{Name: "Cost " + cost, TypeLine: "Artifact", ManaCost: cost}
}

func f109SetHand(me *game.Player, n int) {
	me.Hand.Cards = nil
	for i := 0; i < n; i++ {
		me.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Hand card", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	}
}

// --- Obsessive Collector ---

func TestF109ObsessiveCollectorSeeksTheManaValueOfItsHandSize(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	coll := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Obsessive Collector", OracleID: f109Collector, TypeLine: "Creature — Spirit", Power: 4, Toughness: 4})
	f109SetHand(me, 3)
	ids := effectstest.GsSetLibrary(me, f109MV(1), f109MV(2), f109MV(3), f109MV(4))
	effectstest.DealCombatDamageToPlayer(g, coll, opp.ID, 4)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(ids[2]) || me.Hand.Size() != 4 {
		t.Errorf("hand %d, holds the mana value 3 card: %v; want only that card sought", me.Hand.Size(), me.Hand.Contains(ids[2]))
	}
}

func TestF109ObsessiveCollectorFindsNothingWhenNoCardMatches(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	coll := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Obsessive Collector", OracleID: f109Collector, TypeLine: "Creature — Spirit", Power: 4, Toughness: 4})
	f109SetHand(me, 2)
	effectstest.GsSetLibrary(me, f109MV(1), f109MV(4))
	effectstest.DealCombatDamageToPlayer(g, coll, opp.ID, 4)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != 2 || len(me.Library.Cards) != 2 {
		t.Errorf("hand %d library %d, want 2 and 2: no card has mana value 2", me.Hand.Size(), len(me.Library.Cards))
	}
}

// --- Kindred Denial ---

func TestF109KindredDenialCountersAndSeeksTheSpellsManaValue(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	spell := effectstest.CastFromHandForTest(t, g, me, "Three Bear", "Creature — Bear", "{1}{G}{G}", "", game.CastSpellParams{})
	ids := effectstest.GsSetLibrary(me, f109MV(1), f109MV(3), f109MV(5))
	effectstest.B06AddMana(me, "U", "U", "C", "C")
	effectstest.CastFromHandForTest(t, g, me, "Kindred Denial", "Instant", "{2}{U}{U}", f109Denial, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(spell)})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(spell) {
		t.Error("the countered creature entered")
	}
	if !me.Hand.Contains(ids[1]) || me.Hand.Contains(ids[0]) || me.Hand.Contains(ids[2]) {
		t.Error("the seek did not take exactly the mana value 3 card")
	}
}

func TestF109KindredDenialNeedsATargetSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.B06AddMana(me, "U", "U", "C", "C")
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Kindred Denial", TypeLine: "Instant", ManaCost: "{2}{U}{U}", OracleID: f109Denial, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err == nil {
		t.Error("cast with no target spell")
	}
}

// --- Settle the Wilds ---

func TestF109SettleTheWildsSeeksATappedBasicThenAPermanentByLandCount(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Island", TypeLine: "Basic Land — Island"})
	ids := effectstest.GsSetLibrary(me,
		f109Card("Nonbasic", "Land", ""),
		f109Card("Mountain", "Basic Land — Mountain", ""),
		f109MV(2), f109MV(3), f109Card("Three Spell", "Instant", "{1}{G}{G}"))
	effectstest.B06AddMana(me, "G", "C", "C")
	effectstest.CastFromHandForTest(t, g, me, "Settle the Wilds", "Sorcery", "{2}{G}", f109Settle, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	land := effectstest.FindBattlefieldCardForTest(g, ids[1])
	if land == nil || !land.Tapped || land.Controller != me.ID {
		t.Fatalf("the basic land did not enter tapped under the caster: %+v", land)
	}
	if !me.Hand.Contains(ids[3]) || me.Hand.Contains(ids[2]) || me.Hand.Contains(ids[4]) {
		t.Error("the permanent seek did not take the mana value 3 permanent (three lands now)")
	}
}

func TestF109SettleTheWildsFindsNothingInAnEmptyLibrary(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.GsSetLibrary(me)
	hand := me.Hand.Size()
	effectstest.B06AddMana(me, "G", "C", "C")
	effectstest.CastFromHandForTest(t, g, me, "Settle the Wilds", "Sorcery", "{2}{G}", f109Settle, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand {
		t.Errorf("hand %d, want %d", me.Hand.Size(), hand)
	}
}

// --- Soulstealer Axe ---

func TestF109SoulstealerAxeSeeksTheDamageDealt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.ApaPush(g, me.ID, me.ID, effectstest.ApaCreature("Bear", "", 3, 3))
	axe := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Soulstealer Axe", OracleID: f109Axe, TypeLine: "Artifact — Equipment"})
	effectstest.B06AddMana(me, "C", "C")
	effectstest.ApaActivate(t, g, me, axe, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bear)})
	if !effectstest.EffectiveAbilitiesContain(t, g, bear, "trample") {
		t.Error("the equipped creature lacks trample")
	}
	ids := effectstest.GsSetLibrary(me, f109MV(1), f109MV(3), f109MV(5))
	effectstest.DealCombatDamageToPlayer(g, bear, opp.ID, 3)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(ids[1]) || me.Hand.Contains(ids[0]) || me.Hand.Contains(ids[2]) {
		t.Error("the axe did not seek the card with mana value equal to the damage")
	}
}

func TestF109SoulstealerAxeIgnoresAnUnequippedCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.ApaPush(g, me.ID, me.ID, effectstest.ApaCreature("Bear", "", 3, 3))
	effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Soulstealer Axe", OracleID: f109Axe, TypeLine: "Artifact — Equipment"})
	effectstest.GsSetLibrary(me, f109MV(3))
	hand := me.Hand.Size()
	effectstest.DealCombatDamageToPlayer(g, bear, opp.ID, 3)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand {
		t.Error("an unequipped creature's damage sought a card")
	}
}

// --- Excogitator Sphinx ---

func TestF109ExcogitatorSphinxSacrificesAClueToSeekAnInstantOrSorcery(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	sphinx := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Excogitator Sphinx", OracleID: f109Sphinx, TypeLine: "Creature — Sphinx Detective", Power: 4, Toughness: 4})
	clue := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Clue", TypeLine: "Artifact — Clue"})
	ids := effectstest.GsSetLibrary(me, f109Card("Bear", "Creature — Bear", "{1}{G}"), f109Card("Opt", "Instant", "{U}"))
	effectstest.B06AddMana(me, "C")
	effectstest.ApaActivate(t, g, me, sphinx, 0, game.ActivateAbilityParams{SacrificeIDs: []uuid.UUID{clue}})
	if !me.Hand.Contains(ids[1]) || me.Hand.Contains(ids[0]) {
		t.Error("the seek did not take the instant")
	}
	if effectstest.FindBattlefieldCardForTest(g, clue) != nil {
		t.Error("the Clue was not sacrificed")
	}
}

func TestF109ExcogitatorSphinxInvestigatesWhenYourCreaturesConnect(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Excogitator Sphinx", OracleID: f109Sphinx, TypeLine: "Creature — Sphinx Detective", Power: 4, Toughness: 4})
	bear := effectstest.ApaPush(g, me.ID, me.ID, effectstest.ApaCreature("Bear", "", 2, 2))
	effectstest.DealCombatDamageToPlayer(g, bear, opp.ID, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.TokensNamedControlledBy(g, "Clue", me.ID); n != 1 {
		t.Errorf("%d Clues, want 1", n)
	}
}

// --- Hollowhenge Wrangler ---

func TestF109HollowhengeWranglerSeeksALandWhenItEnters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	ids := effectstest.GsSetLibrary(me, f109Card("Bear", "Creature — Bear", "{1}{G}"), f109Card("Forest", "Basic Land — Forest", ""))
	effectstest.B06AddMana(me, "G", "G", "C", "C", "C")
	effectstest.CastFromHandForTest(t, g, me, "Hollowhenge Wrangler", "Creature — Elemental", "{3}{G}{G}", f109Wrangler, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(ids[1]) || me.Hand.Contains(ids[0]) {
		t.Error("the enters trigger did not seek the land")
	}
}

func f109ConjuredBeasts(p *game.Player) int {
	n := 0
	for _, c := range p.Hand.Cards {
		if c.Name == "Hollowhenge Beast" {
			n++
		}
	}
	return n
}

func TestF109HollowhengeWranglerDiscardsALandToConjureABeast(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	wrangler := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Hollowhenge Wrangler", OracleID: f109Wrangler, TypeLine: "Creature — Elemental", Power: 6, Toughness: 6})
	me.Hand.Cards = nil
	forest := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: forest, Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
	effectstest.ApaActivate(t, g, me, wrangler, 0, game.ActivateAbilityParams{DiscardIDs: []uuid.UUID{forest}})
	if f109ConjuredBeasts(me) != 1 || me.Hand.Contains(forest) {
		t.Errorf("hand %d, beasts %d, land still in hand %v", me.Hand.Size(), f109ConjuredBeasts(me), me.Hand.Contains(forest))
	}
}

func TestF109HollowhengeWranglerNeedsALandToDiscard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	wrangler := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Hollowhenge Wrangler", OracleID: f109Wrangler, TypeLine: "Creature — Elemental", Power: 6, Toughness: 6})
	me.Hand.Cards = nil
	me.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Bear", TypeLine: "Creature — Bear", Owner: me.ID, Controller: me.ID})
	if err := g.ActivateCatalogAbility(me.ID, wrangler, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("activated with no land card in hand")
	}
}

func TestF109HollowhengeWranglerActivatesFromTheGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	id := uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: id, Name: "Hollowhenge Wrangler", OracleID: f109Wrangler, TypeLine: "Creature — Elemental", Power: 6, Toughness: 6, Owner: me.ID, Controller: me.ID})
	me.Hand.Cards = nil
	forest := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: forest, Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
	if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{forest}}); err != nil {
		t.Fatalf("activating from the graveyard: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if f109ConjuredBeasts(me) != 1 {
		t.Errorf("%d Beasts conjured from the graveyard activation, want 1", f109ConjuredBeasts(me))
	}
}

// --- Inquisitor Captain ---

func f109Creatures(n int) []game.Card {
	var out []game.Card
	for i := 0; i < n; i++ {
		out = append(out, game.Card{Name: "Cheap creature", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2})
	}
	return out
}

func f109CastCaptain(t *testing.T, g *game.Game, me *game.Player) {
	t.Helper()
	effectstest.B06AddMana(me, "W", "C", "C", "C")
	effectstest.CastFromHandForTest(t, g, me, "Inquisitor Captain", "Creature — Human Cleric", "{3}{W}", f109Inquisitor, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
}

func TestF109InquisitorCaptainSeeksTwoPutsOneOntoTheBattlefieldAndShufflesTheOther(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	ids := effectstest.GsSetLibrary(me, f109Creatures(20)...)
	f109CastCaptain(t, g, me)
	var sought []uuid.UUID
	for _, id := range ids {
		if me.Hand.Contains(id) {
			sought = append(sought, id)
		}
	}
	if len(sought) != 2 {
		t.Fatalf("%d sought cards in hand, want 2", len(sought))
	}
	effectstest.AnswerChooseCards(t, g, me.ID, sought[1])
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.FindBattlefieldCardForTest(g, sought[1]); c == nil || c.Controller != me.ID {
		t.Error("the chosen card did not enter the battlefield")
	}
	if me.Hand.Contains(sought[0]) || !effectstest.LibraryContains(me, sought[0]) {
		t.Error("the other sought card was not shuffled into the library")
	}
	if len(me.Library.Cards) != 19 {
		t.Errorf("library %d, want 19 (20 minus the two sought plus the shuffled one)", len(me.Library.Cards))
	}
}

func TestF109InquisitorCaptainDoesNothingBelowTwentyCreatureCards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.GsSetLibrary(me, f109Creatures(19)...)
	me.Hand.Cards = nil
	f109CastCaptain(t, g, me)
	if me.Hand.Size() != 0 || len(me.Library.Cards) != 19 {
		t.Errorf("hand %d library %d, want 0 and 19: 19 cards is under the threshold", me.Hand.Size(), len(me.Library.Cards))
	}
}

func TestF109InquisitorCaptainNeedsToHaveBeenCast(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.GsSetLibrary(me, f109Creatures(25)...)
	me.Hand.Cards = nil
	effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Inquisitor Captain", OracleID: f109Inquisitor, TypeLine: "Creature — Human Cleric", Power: 3, Toughness: 3})
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != 0 {
		t.Errorf("hand %d: a permanent that was put onto the battlefield was not cast", me.Hand.Size())
	}
}

// --- Sleuth Instructor ---

func TestF109SleuthInstructorCloaksASoughtCreatureWhenTurnedFaceUpOnlyOnce(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	ids := effectstest.GsSetLibrary(me,
		f109Card("Elephant", "Creature — Elephant", "{1}{W}"),
		f109Card("Big Bear", "Creature — Bear", "{3}{G}{G}"),
		f109Card("Spell", "Instant", "{W}"),
		f109Card("Small Bear", "Creature — Bear", "{1}{G}"),
		f109Card("Other Bear", "Creature — Bear", "{G}"))
	inst := effectstest.MkmB1CastFaceDown(t, g, "Sleuth Instructor", "Creature — Elephant Detective", f109Instructor, 3, 2)
	effectstest.MkmB1TurnFaceUp(t, g, me, inst, "W", "C")
	effectstest.PassPriorityAroundTable(t, g)
	cloaked := 0
	for _, id := range []uuid.UUID{ids[3], ids[4]} {
		if c := effectstest.FindBattlefieldCardForTest(g, id); c != nil && c.FaceDown && c.Controller == me.ID {
			cloaked++
		}
	}
	if cloaked != 1 {
		t.Errorf("%d eligible creatures cloaked, want exactly 1", cloaked)
	}
	for _, id := range ids[:3] {
		if effectstest.FindBattlefieldCardForTest(g, id) != nil {
			t.Error("an Elephant, a big creature or a noncreature card was cloaked")
		}
	}
}
