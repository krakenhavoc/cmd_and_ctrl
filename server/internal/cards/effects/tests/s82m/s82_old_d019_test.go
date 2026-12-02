package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d019_test.go — Odyssey, gap batch d019 (#5613). Each test plays the
// real catalog entry.

const (
	d019Melody   = "1ed80dd0-0980-4830-aad2-5b78ca373098"
	d019Frenzy   = "705b4da3-d463-4808-b79c-dc0c1830945a"
	d019Gift     = "842bb10a-f056-4db8-a341-2d20796b99ba"
	d019Psychatg = "d7c4da85-d1a5-4a27-812d-65d8ee1494dd"
	d019Illusion = "17f78719-d86a-4a00-b83f-7a06bec844f7"
	d019Elephant = "9daed342-e773-43ec-a8e2-98126b505e8a"
	d019Recoup   = "f80d151c-7489-4189-8c5b-6d2a730d238e"
	d019Repel    = "6e072b3a-7a83-4d77-bae3-72de0e646b81"
	d019Vampire  = "a5dabc98-0db9-4b4f-b2d2-f74dbd022d22"
	d019Wanderer = "cb1e5b14-e440-4ca9-b3f4-e770e158bf69"

	d019AuraType = "Enchantment — Aura"
)

func TestOldD019EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d019Melody: "Piper's Melody", d019Frenzy: "Primal Frenzy", d019Gift: "Psionic Gift",
		d019Psychatg: "Psychatog", d019Illusion: "Pulsating Illusion", d019Elephant: "Rabid Elephant",
		d019Recoup: "Recoup", d019Repel: "Repel", d019Vampire: "Repentant Vampire", d019Wanderer: "Resilient Wanderer",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %v, caveats %v; want Full with none", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func d019Spare(p *game.Player) uuid.UUID {
	return effectstest.HandCardFull(p, "Spare", "Instant", "{U}", "", []string{"U"})
}

func d019Attach(g *game.Game, owner uuid.UUID, name, oracle string, host uuid.UUID) uuid.UUID {
	aura := effectstest.PushCatalogPermanent(g, owner, name, d019AuraType, oracle, false)
	g.WithWriteLock(func() {
		effectstest.FindBattlefieldCardForTest(g, aura).AttachedTo = game.TargetRef{Kind: game.TargetCard, ID: host}
	})
	return aura
}

func TestOldD019PipersMelodyShufflesAnyNumberOfCreatureCardsIntoYourLibrary(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	a := effectstest.PushGraveyardCardTyped(me, "Dead A", "Creature — Bear")
	b := effectstest.PushGraveyardCardTyped(me, "Dead B", "Creature — Bear")
	kept := effectstest.PushGraveyardCardTyped(me, "Dead C", "Creature — Bear")
	effectstest.ToMainForCost(t, g)
	lib := me.Library.Size()
	effectstest.CastCatalogSpell(t, g, "Piper's Melody", "Sorcery", d019Melody, effectstest.CardTargets(a, b))
	effectstest.PassPriorityAroundTable(t, g)
	if me.Library.Size() != lib+2 || me.Graveyard.Contains(a) || me.Graveyard.Contains(b) {
		t.Errorf("library %d → %d, want two creature cards shuffled in", lib, me.Library.Size())
	}
	if !me.Graveyard.Contains(kept) {
		t.Error("an untargeted creature card left the graveyard")
	}
}

func TestOldD019PrimalFrenzyGivesTrample(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.ToMainForCost(t, g)
	effectstest.AuraCast(t, g, "Primal Frenzy", d019Frenzy, bear)
	if !effectstest.HasEffectiveKeyword(t, g, bear, "trample") {
		t.Error("the enchanted creature did not gain trample")
	}
}

func TestOldD019PsionicGiftLetsTheEnchantedCreaturePing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	host := effectstest.B12Creature(g, me.ID, "Host", "Creature — Ogre", 3, 3)
	d019Attach(g, me.ID, "Psionic Gift", d019Gift, host)
	effectstest.AdvanceToMain(t, g)
	idx, ref := effectstest.GrantedActivatedIndex(t, g, host)
	if idx < 0 {
		t.Fatal("the enchanted creature has no granted ability")
	}
	life := opp.Life
	effectstest.B16Activate(t, g, me.ID, host, idx, game.ActivateAbilityParams{Ref: ref, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}})
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-1 {
		t.Errorf("life %d → %d, want 1 damage", life, opp.Life)
	}
	if !effectstest.B16Tapped(t, g, host) {
		t.Error("the ability did not tap the creature")
	}
}

func TestOldD019PsychatogGrowsFromADiscardOrTwoGraveyardCards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	tog := effectstest.B12Push(g, me.ID, "Psychatog", "Creature — Atog", d019Psychatg, 1, 2)
	effectstest.Pr7Activate(t, g, me.ID, tog, 0, game.ActivateAbilityParams{DiscardIDs: []uuid.UUID{d019Spare(me)}})
	if p, tough := effectstest.PtOf(t, g, tog); p != 2 || tough != 3 {
		t.Fatalf("after a discard it is %d/%d, want 2/3", p, tough)
	}
	x := effectstest.PushGraveyardCardTyped(me, "X", "Sorcery")
	y := effectstest.PushGraveyardCardTyped(me, "Y", "Sorcery")
	effectstest.Pr7Activate(t, g, me.ID, tog, 1, game.ActivateAbilityParams{ExileIDs: []uuid.UUID{x, y}})
	if p, tough := effectstest.PtOf(t, g, tog); p != 3 || tough != 4 {
		t.Errorf("after exiling two it is %d/%d, want 3/4", p, tough)
	}
	if !effectstest.InExile(g, x) || !effectstest.InExile(g, y) {
		t.Error("the two graveyard cards were not exiled")
	}
}

func TestOldD019PulsatingIllusionGetsPlusFourOncePerTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	ill := effectstest.B12Push(g, me.ID, "Pulsating Illusion", "Creature — Illusion", d019Illusion, 0, 1)
	effectstest.AssertKeywords(t, g, ill, "flying")
	effectstest.Pr7Activate(t, g, me.ID, ill, 0, game.ActivateAbilityParams{DiscardIDs: []uuid.UUID{d019Spare(me)}})
	if p, tough := effectstest.PtOf(t, g, ill); p != 4 || tough != 5 {
		t.Errorf("it is %d/%d, want 4/5", p, tough)
	}
	if err := g.ActivateCatalogAbility(me.ID, ill, 0, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{d019Spare(me)}}); err == nil {
		t.Error("activated twice in one turn")
	}
}

func TestOldD019RabidElephantGetsPlusTwoPerBlocker(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	ele := effectstest.B12Push(g, me.ID, "Rabid Elephant", "Creature — Elephant", d019Elephant, 3, 4)
	b1 := effectstest.B12Creature(g, opp.ID, "Blocker 1", "Creature — Bear", 1, 1)
	b2 := effectstest.B12Creature(g, opp.ID, "Blocker 2", "Creature — Bear", 1, 1)
	effectstest.BrAttack(t, g, ele)
	for _, b := range []uuid.UUID{b1, b2} {
		if err := g.DeclareBlocker(b, ele); err != nil {
			t.Fatalf("DeclareBlocker: %v", err)
		}
	}
	effectstest.LockInBlocks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.PtOf(t, g, ele); p != 7 || tough != 8 {
		t.Errorf("blocked by two it is %d/%d, want 7/8", p, tough)
	}
}

func TestOldD019RecoupGivesASorceryCardFlashbackAndHasItsOwn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	spec, ok := effects.Lookup(d019Recoup)
	if !ok || len(spec.AlternativeCosts) != 1 {
		t.Fatalf("Recoup does not declare its own flashback: %v", spec.AlternativeCosts)
	}
	sorcery := effectstest.SeedGraveyardCard(t, g, "Their Sorcery", "Sorcery", "test-d019-sorcery")
	instant := effectstest.SeedGraveyardCard(t, g, "Their Instant", "Instant", "test-d019-instant")
	effectstest.ToMainForCost(t, g)
	if err := effectstest.CastCatalogSpellErr(t, g, "Recoup", "Sorcery", d019Recoup, effectstest.CardTargets(instant)); err == nil {
		t.Error("Recoup targeted an instant card")
	}
	effectstest.CastCatalogSpell(t, g, "Recoup", "Sorcery", d019Recoup, effectstest.CardTargets(sorcery))
	effectstest.PassPriorityAroundTable(t, g)
	perm := effectstest.GrantedPermissionOn(g, me.ID, sorcery, game.ZoneGraveyard)
	if !perm.Granted() || perm.AltCostKey != "flashback" || !perm.ExileOnResolution {
		t.Errorf("the sorcery card did not gain flashback: %+v", perm)
	}
}

func TestOldD019RepelPutsACreatureOnTopOfItsOwnersLibrary(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	bear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.ToMainForCost(t, g)
	effectstest.CastCatalogSpell(t, g, "Repel", "Instant", d019Repel, effectstest.CardTargets(bear))
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bear) || !opp.Library.Contains(bear) {
		t.Errorf("on battlefield=%v, in library=%v; want it on top of its owner's library", g.Battlefield.Contains(bear), opp.Library.Contains(bear))
	}
}

func TestOldD019RepentantVampireGrowsAndAtThresholdIsWhiteAndKillsBlackCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	vamp := effectstest.B12Push(g, me.ID, "Repentant Vampire", "Creature — Vampire", d019Vampire, 3, 3)
	effectstest.AssertKeywords(t, g, vamp, "flying")
	black := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Black Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Colors: []string{"B"}})
	if idx, _ := effectstest.GrantedActivatedIndex(t, g, vamp); idx >= 0 {
		t.Fatal("it has the destroy ability before threshold")
	}
	for _, c := range effectstest.EffectiveColors(t, g, vamp) {
		if c == "W" {
			t.Fatal("it is white before threshold")
		}
	}
	effectstest.BlbMPFillGraveyard(g, me, 7)
	white := false
	for _, c := range effectstest.EffectiveColors(t, g, vamp) {
		white = white || c == "W"
	}
	if !white {
		t.Error("it is not white at threshold")
	}
	idx, ref := effectstest.GrantedActivatedIndex(t, g, vamp)
	if idx < 0 {
		t.Fatal("it has no destroy ability at threshold")
	}
	effectstest.AdvanceToMain(t, g)
	effectstest.B16Activate(t, g, me.ID, vamp, idx, game.ActivateAbilityParams{Ref: ref, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: black}}})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(black) {
		t.Error("the black creature was not destroyed")
	}
}

func TestOldD019ResilientWandererDiscardsForProtection(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	w := effectstest.B12Push(g, me.ID, "Resilient Wanderer", "Creature — Human Nomad", d019Wanderer, 2, 3)
	effectstest.AssertKeywords(t, g, w, "first strike")
	hand := me.Hand.Size()
	spare := d019Spare(me)
	effectstest.Pr7Activate(t, g, me.ID, w, 0, game.ActivateAbilityParams{DiscardIDs: []uuid.UUID{spare}})
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand {
		t.Errorf("hand %d → %d, want the spare discarded", hand, me.Hand.Size())
	}
	if c := effectstest.PendingOfKind(g, game.PendingChoiceColor); c == nil {
		t.Error("no colour choice was offered")
	}
}
