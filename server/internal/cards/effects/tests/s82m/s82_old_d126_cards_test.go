package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d126_cards_test.go — S82 gap batch d126 (#5460): Mystery Booster
// Commander. Every test plays the real catalog entry through the engine.

const (
	d126Case      = "2215d2f4-0b85-43f3-a0b1-19f89adea3ca"
	d126Massimo   = "aa27c281-b909-4274-8216-6fd0be78b3c9"
	d126Highwater = "75d7f864-1240-43f5-8dd5-a5f7577bfa5b"
	d126Croc      = "f4f925ad-c2d6-496f-b4ff-ca07a6ea0562"
	d126Fblthp    = "ba5a7ac0-b625-42e9-af05-2680a01a95ed"
)

func TestS82OldD126EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d126Case: "Case of the Lost Witness", d126Massimo: "Massimo, the Magician",
		d126Highwater: "Miss Highwater", d126Croc: "Perforator Crocodile",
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

// d126Settle answers trigger-order prompts and passes until the table is quiet.
func d126Settle(t *testing.T, g *game.Game) {
	t.Helper()
	for i := 0; i < 8; i++ {
		for _, p := range g.Seats {
			effectstest.AnswerOpenOrderingIfAny(t, g, p.ID)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if len(g.PendingChoices) == 0 {
			return
		}
	}
}

func d126Creature(g *game.Game, owner uuid.UUID, name string, p, tough int) uuid.UUID {
	id := uuid.New()
	g.WithWriteLock(func() {
		g.Battlefield.PushTop(game.Card{
			InstanceID: id, Name: name, TypeLine: "Creature — Bear", Power: p, Toughness: tough,
			Owner: owner, Controller: owner,
		})
	})
	return id
}

// --- Perforator Crocodile ----------------------------------------------------

// One real Stab Wound per creature the opponents control, each attached to
// its own creature; the controller's creatures get none.
func TestS82OldD126PerforatorCrocodileAttachesAStabWoundToEachOpposingCreature(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	opp1, opp2 := g.Seats[(g.Turn.ActiveSeat+1)%4], g.Seats[(g.Turn.ActiveSeat+2)%4]
	mine := d126Creature(g, me.ID, "Mine", 2, 5)
	a := d126Creature(g, opp1.ID, "A", 3, 3)
	b := d126Creature(g, opp1.ID, "B", 4, 4)
	c := d126Creature(g, opp2.ID, "C", 2, 3)
	effectstest.EnterFromHand(t, g, me.ID, "Perforator Crocodile", "Creature — Crocodile", d126Croc)
	d126Settle(t, g)

	hosts := map[uuid.UUID]int{}
	for _, card := range g.BattlefieldCardsForEffect() {
		if card.Name != "Stab Wound" {
			continue
		}
		if !card.Conjured || card.Controller != me.ID {
			t.Errorf("Stab Wound conjured=%v controller=%v, want a conjured card under the Crocodile's controller", card.Conjured, card.Controller)
		}
		hosts[card.AttachedTo.ID]++
	}
	for _, id := range []uuid.UUID{a, b, c} {
		if hosts[id] != 1 {
			t.Errorf("host %s has %d Stab Wounds, want 1", id, hosts[id])
		}
	}
	if hosts[mine] != 0 || len(hosts) != 3 {
		t.Errorf("hosts = %v, want exactly the three opposing creatures", hosts)
	}
	// Stab Wound is a real catalog Aura: -2/-2 on its host.
	if p := effectstest.PowerOf(t, g, a); p != 1 {
		t.Errorf("A's power = %d, want 1 (3 - 2)", p)
	}
	if p := effectstest.PowerOf(t, g, c); p != 0 {
		t.Errorf("C's power = %d, want 0 (2 - 2)", p)
	}
}

func TestS82OldD126PerforatorCrocodileHasCycling(t *testing.T) {
	spec, _ := effects.Lookup(d126Croc)
	if len(spec.Activated) != 1 || !spec.Activated[0].Cycling {
		t.Fatalf("activated = %+v, want cycling {1}{B}", spec.Activated)
	}
}

// --- Case of the Lost Witness --------------------------------------------------

func TestS82OldD126CaseConjuresFourFblthpShufflesAndDraws(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	before := me.Library.Size()
	effectstest.EnterFromHand(t, g, me.ID, "Case of the Lost Witness", "Enchantment — Case", d126Case)
	d126Settle(t, g)
	fblthps := 0
	for _, c := range me.Library.Cards {
		if c.Conjured && c.Name == "Fblthp, the Lost" {
			fblthps++
		}
	}
	// Four joined the library and one card was drawn: the net is +3, and a
	// drawn Fblthp would be in hand (the shuffle may put one on top).
	for _, c := range me.Hand.Cards {
		if c.Conjured && c.Name == "Fblthp, the Lost" {
			fblthps++
		}
	}
	if fblthps != 4 {
		t.Errorf("conjured Fblthps found = %d, want 4", fblthps)
	}
	if me.Library.Size() != before+3 || me.Hand.Size() != 1 {
		t.Errorf("library %d (was %d), hand %d: want +4 conjured, -1 drawn", me.Library.Size(), before, me.Hand.Size())
	}
}

func TestS82OldD126CaseSolvesOnlyWithALegendaryHomunculus(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	id := effectstest.B12Push(g, me.ID, "Case of the Lost Witness", "Enchantment — Case", d126Case, 0, 0)
	effectstest.B12Push(g, me.ID, "Homunculus", "Creature — Homunculus", "", 1, 1)
	effectstest.B12Push(g, me.ID, "Legendary Bear", "Legendary Creature — Bear", "", 2, 2)
	if effectstest.MkmAC2EndStepSolves(t, g, id) {
		t.Fatal("solved without a legendary Homunculus")
	}
	effectstest.B12Push(g, me.ID, "Fblthp, the Lost", "Legendary Creature — Homunculus", d126Fblthp, 1, 1)
	for i := 0; i < 400 && !effectstest.MkmB1Solved(g, id); i++ {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	if !effectstest.MkmB1Solved(g, id) {
		t.Fatal("not solved with a legendary Homunculus")
	}
}

// Solved: the top card is looked at privately and lands and spells of any
// type are played from it; unsolved, neither.
func TestS82OldD126CaseSolvedPlaysLandsAndSpellsFromTheTop(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.ToMain(t, g)
	id := effectstest.B12Push(g, me.ID, "Case of the Lost Witness", "Enchantment — Case", d126Case, 0, 0)
	land := effectstest.SeedTopOfLibrary(me, game.Card{Name: "Top Forest", TypeLine: "Basic Land — Forest"})
	if effectstest.TopVisibleTo(g, me.ID, me.ID) {
		t.Error("the top card is visible before the Case is solved")
	}
	if err := g.CastSpell(me.ID, land, game.CastSpellParams{FromZone: "library", Strict: true}); err == nil {
		t.Fatal("played a land off the top before the Case was solved")
	}
	effectstest.MkmAC2Solve(t, g, id)
	if !effectstest.TopVisibleTo(g, me.ID, me.ID) || effectstest.TopVisibleTo(g, me.ID, opp.ID) {
		t.Error("the look should be private to the Case's controller once solved")
	}
	if err := g.CastSpell(me.ID, land, game.CastSpellParams{FromZone: "library"}); err != nil {
		t.Fatalf("play a land off the top: %v", err)
	}
	for _, c := range []struct{ name, typeLine string }{
		{"Top Bear", "Creature — Bear"}, {"Top Sorcery", "Sorcery"}, {"Top Artifact", "Artifact"}, {"Top Instant", "Instant"},
	} {
		card := effectstest.SeedTopOfLibrary(me, game.Card{Name: c.name, TypeLine: c.typeLine, ManaCost: "{0}"})
		if !effectstest.GrantedPermissionOn(g, me.ID, card, game.ZoneLibrary).Granted() {
			t.Errorf("%s: no cast permission off the top", c.name)
		}
	}
}

// --- Miss Highwater ----------------------------------------------------------

// d126Hit puts a Miss Highwater on seat 0's side, attacks seat 1 with it and
// runs combat damage; the table stops at the trigger's prompt if there is one.
func d126Hit(t *testing.T, g *game.Game) (me, opp *game.Player, hw uuid.UUID) {
	t.Helper()
	me, opp = g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	hw = effectstest.B12Push(g, me.ID, "Miss Highwater", "Legendary Creature — Demon Advisor", d126Highwater, 5, 3)
	effectstest.DeclareAttack(t, g, opp.ID, hw)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	return me, opp, hw
}

// The damaged player says yes: their hand goes, they draw seven and get a
// contract counter; when they lose the game their artifacts and creatures
// are copied as tokens under Miss Highwater's controller.
func TestS82OldD126MissHighwaterContractDrawsSevenAndCopiesOnLoss(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	g.Seats[0].Hand.PushTop(game.NewCard("Old A", g.Seats[0].ID))
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	for i := 0; i < 3; i++ {
		opp.Hand.PushTop(game.NewCard("Old card", opp.ID))
	}
	d126Creature(g, opp.ID, "Their Bear", 2, 2)
	_, _, _ = d126Hit(t, g)
	effectstest.PassPriorityUntilChoice(t, g)
	if effectstest.LatestConfirmFor(g, opp.ID) == nil {
		t.Fatalf("the damaged player was not asked: %+v", g.PendingChoices)
	}
	effectstest.AnswerMayChoice(t, g, opp.ID, true)
	d126Settle(t, g)
	if n := opp.Counters[game.CounterContract]; n != 1 {
		t.Fatalf("contract counters = %d, want 1", n)
	}
	if opp.Hand.Size() != 7 {
		t.Errorf("hand = %d, want exactly the seven drawn", opp.Hand.Size())
	}
	for _, c := range opp.Hand.Cards {
		if c.Name == "Old card" {
			t.Error("the old hand was not discarded")
		}
	}
	if err := g.Concede(opp.ID); err != nil {
		t.Fatalf("concede: %v", err)
	}
	d126Settle(t, g)
	copies := 0
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == me.ID && c.Name == "Their Bear" && c.IsToken() {
			copies++
		}
	}
	if copies != 1 {
		t.Errorf("token copies of their Bear under Miss Highwater's controller = %d, want 1", copies)
	}
}

// Saying no changes nothing: no discard, no draw, no counter.
func TestS82OldD126MissHighwaterDeclined(t *testing.T) {
	g, _, opp := effectstest.EoTable(t)
	for i := 0; i < 3; i++ {
		opp.Hand.PushTop(game.NewCard("Old card", opp.ID))
	}
	_, _, _ = d126Hit(t, g)
	effectstest.PassPriorityUntilChoice(t, g)
	effectstest.AnswerMayChoice(t, g, opp.ID, false)
	d126Settle(t, g)
	if opp.Hand.Size() != 3 || opp.Counters[game.CounterContract] != 0 {
		t.Errorf("hand %d, counters %d after a no, want 3 and 0", opp.Hand.Size(), opp.Counters[game.CounterContract])
	}
}

// A player who already has a contract counter is not asked (the trigger
// event names a player who doesn't have one).
func TestS82OldD126MissHighwaterSkipsAPlayerWithAContractCounter(t *testing.T) {
	g, _, opp := effectstest.EoTable(t)
	g.WithWriteLock(func() {
		if opp.Counters == nil {
			opp.Counters = map[string]int{}
		}
		opp.Counters[game.CounterContract] = 1
	})
	_, _, _ = d126Hit(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestConfirmFor(g, opp.ID) != nil {
		t.Fatal("a player who already has a contract counter was asked")
	}
	if opp.Counters[game.CounterContract] != 1 {
		t.Errorf("counters = %d, want it left at 1", opp.Counters[game.CounterContract])
	}
}

// --- Massimo, the Magician -----------------------------------------------------

const d126Opt = "713332c1-5bd8-400f-bfff-c1ca0697a043"

func d126OptInGraveyard(me *game.Player) uuid.UUID {
	id := uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: id, Name: "Opt", TypeLine: "Instant", ManaCost: "{U}", OracleID: d126Opt, Owner: me.ID, Controller: me.ID})
	return id
}

// d126Grants counts the layer-6 ability grants recorded on a creature.
func d126Grants(g *game.Game, id uuid.UUID) int {
	n := 0
	g.ReadSnapshot(func() {
		for _, se := range g.ScopedEffects {
			for _, a := range se.Affected {
				if a.ID != id {
					continue
				}
				for _, m := range se.Mods {
					if m.Kind == game.ModGrantAbilities {
						n++
					}
				}
			}
		}
	})
	return n
}

// d126MassimoEnter plays Massimo, an Opt in the graveyard and a Bear that
// enters; the trigger's target is Opt. The Bear is then free of summoning
// sickness for the attack.
func d126MassimoEnter(t *testing.T, g *game.Game, me *game.Player) (bear, opt uuid.UUID) {
	t.Helper()
	effectstest.B12Push(g, me.ID, "Massimo, the Magician", "Legendary Creature — Cat Wizard", d126Massimo, 3, 2)
	opt = d126OptInGraveyard(me)
	bear = effectstest.EnterFromHand(t, g, me.ID, "Fblthp, the Lost", "Legendary Creature — Homunculus", d126Fblthp)
	effectstest.PassPriorityUntilChoice(t, g)
	effectstest.AnswerTriggerTargets(t, g, me.ID, opt)
	d126Settle(t, g)
	g.WithWriteLock(func() {
		if c := effectstest.FindBattlefieldCardForTest(g, bear); c != nil {
			c.SummonedThisTurn = false
		}
	})
	return bear, opt
}

// The exiled card is linked to the creature that entered, which gains the
// copy ability; a creature that entered with nothing to exile gains none.
func TestS82OldD126MassimoExilesTheCardAndTheCreatureGainsTheAbility(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	bear, opt := d126MassimoEnter(t, g, me)
	exiled, ok := g.LookupCardForEffect(opt)
	if !ok || exiled.ExiledWith.ID != bear {
		t.Fatalf("Opt: in exile=%v, linked to %v, want linked to the Bear %v", ok, exiled.ExiledWith.ID, bear)
	}
	if n := d126Grants(g, bear); n != 1 {
		t.Fatalf("grant records on the creature = %d, want the copy ability once", n)
	}
}

func TestS82OldD126MassimoNothingToExileGrantsNothing(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	effectstest.B12Push(g, me.ID, "Massimo, the Magician", "Legendary Creature — Cat Wizard", d126Massimo, 3, 2)
	me.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Big Spell", TypeLine: "Sorcery", ManaCost: "{2}{R}", Owner: me.ID, Controller: me.ID})
	bear := effectstest.EnterFromHand(t, g, me.ID, "Bear", "Creature — Bear", "")
	effectstest.PassPriorityAroundTable(t, g)
	if n := d126Grants(g, bear); n != 0 {
		t.Errorf("a creature with no exiled card has %d grant records", n)
	}
	if effectstest.FirstPendingTarget(g) != nil {
		t.Error("a mana value 3 sorcery was offered as a target")
	}
}

// The granted ability: combat damage to a player copies the exiled card and
// offers a free cast of the copy; declining leaves the original exiled and
// the copy gone.
func TestS82OldD126MassimoGrantedAbilityCopiesTheExiledCardAndOffersAFreeCast(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	bear, opt := d126MassimoEnter(t, g, me)
	effectstest.DeclareAttack(t, g, opp.ID, bear)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.PassPriorityUntilChoice(t, g)
	offer := effectstest.DiscoverPromptFor(g, me.ID)
	if offer == nil {
		t.Fatalf("no cast offer for the controller: %+v", g.PendingChoices)
	}
	copyID := effectstest.KeywordCastCard(offer)
	if copyID == opt || copyID == uuid.Nil {
		t.Fatalf("the offered card %v is not a copy of Opt %v", copyID, opt)
	}
	if err := g.ResolvePendingChoice(offer.ID, me.ID, nil); err != nil {
		t.Fatalf("declining the free cast: %v", err)
	}
	d126Settle(t, g)
	if z := g.FindCardZoneForEffect(opt); z == nil || z.Kind != game.ZoneExile {
		t.Fatalf("the original Opt left exile (zone %v)", z)
	}
	if z := g.FindCardZoneForEffect(copyID); z != nil {
		t.Errorf("the declined copy still exists in %v", z.Kind)
	}
}

// Accepting casts the copy without paying: Opt's copy goes on the stack and
// resolves (scry 1, draw a card) with the controller's pool empty.
func TestS82OldD126MassimoGrantedAbilityFreeCastResolves(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	bear, opt := d126MassimoEnter(t, g, me)
	effectstest.DeclareAttack(t, g, opp.ID, bear)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.PassPriorityUntilChoice(t, g)
	offer := effectstest.DiscoverPromptFor(g, me.ID)
	if offer == nil {
		t.Fatalf("no cast offer for the controller: %+v", g.PendingChoices)
	}
	before := me.Hand.Size()
	effectstest.AnswerKeywordCast(t, g, offer, true)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerScryIfAsked(t, g, me)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != before+1 {
		t.Errorf("hand %d -> %d, want the copy of Opt to have drawn a card", before, me.Hand.Size())
	}
	if z := g.FindCardZoneForEffect(opt); z == nil || z.Kind != game.ZoneExile {
		t.Errorf("the original Opt is not still in exile (zone %v)", z)
	}
}
