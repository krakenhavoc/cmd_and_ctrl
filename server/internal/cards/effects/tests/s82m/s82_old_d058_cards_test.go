package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Morningtide gap batch d058 (S82, #5592).

const (
	oldD058Doyen       = "b32c3a35-cc77-43fa-96e1-5ec8c0ab056f"
	oldD058Thief       = "a067233b-cff0-45ae-89d9-377e94fcf3b3"
	oldD058Realm       = "e7c3bd74-959c-4b07-b13d-30fe0f0ede2a"
	oldD058Dissolver   = "a138ca33-6ea4-468e-9cfb-c908ee62c516"
	oldD058Sprite      = "c3700173-d23a-4b73-b710-72aae82f0dfd"
	oldD058Borderguard = "b420d983-4edf-4cc1-b442-af2b67e49c76"
	oldD058Zephyrnaut  = "f69e9629-a7f7-4241-bf0c-c8def7d19d66"
	oldD058Exploit     = "61ad3299-474a-400f-a1c1-b86024aca3e8"
	oldD058Crafter     = "d0f81e9c-b890-4fa1-9f7e-868dff33b6a7"
	oldD058Rain        = "7e23a2e7-b8b3-424f-8922-a1adb1db3f4d"
)

func TestOldD058CardsAreFullWithNoCaveats(t *testing.T) {
	for oracle, name := range map[string]string{
		oldD058Doyen: "Greatbow Doyen", oldD058Thief: "Grimoire Thief", oldD058Realm: "Hostile Realm",
		oldD058Dissolver: "Ink Dissolver", oldD058Sprite: "Inspired Sprite", oldD058Borderguard: "Kinsbaile Borderguard",
		oldD058Zephyrnaut: "Kithkin Zephyrnaut", oldD058Exploit: "Knowledge Exploitation",
		oldD058Crafter: "Lightning Crafter", oldD058Rain: "Luminescent Rain",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v as %q (%v, caveats %v)", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// oldD058Upkeep starts the active seat's upkeep with the top of its library seeded
// and the kinship question answered "look at it".
func oldD058Upkeep(t *testing.T, g *game.Game, me *game.Player, topType string) uuid.UUID {
	t.Helper()
	top := effectstest.SeedLibraryTop(me, "Top Card", topType, "{3}{G}")
	effectstest.BeginUpkeep(t, g, me.ID)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	return top
}

func TestOldD058ZephyrnautKinshipPumpsOnASharedType(t *testing.T) {
	for _, shared := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		z := effectstest.B12Push(g, me.ID, "Kithkin Zephyrnaut", "Creature — Kithkin Soldier", oldD058Zephyrnaut, 2, 2)
		tl := "Creature — Bear"
		if shared {
			tl = "Creature — Kithkin Wizard"
		}
		oldD058Upkeep(t, g, me, tl)
		if shared {
			effectstest.AnswerConfirmFor(t, g, me, true)
			effectstest.PassPriorityAroundTable(t, g)
		} else if c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceConfirm, me.ID); c != nil {
			t.Fatal("a reveal was offered for a card that shares no creature type")
		}
		g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked() })
		eff := effectstest.FindBattlefieldCardByID(g, z).Effective()
		if shared && (eff.Power != 4 || eff.Toughness != 4) {
			t.Errorf("kinship Zephyrnaut is %d/%d, want 4/4", eff.Power, eff.Toughness)
		}
		if !shared && (eff.Power != 2 || eff.Toughness != 2) {
			t.Errorf("unrevealed Zephyrnaut is %d/%d, want 2/2", eff.Power, eff.Toughness)
		}
		if got := effectstest.HasKeywordOnBattlefield(t, g, z, "flying"); got != shared {
			t.Errorf("shared %v: flying = %v", shared, got)
		}
		if got := effectstest.HasKeywordOnBattlefield(t, g, z, "vigilance"); got != shared {
			t.Errorf("shared %v: vigilance = %v", shared, got)
		}
	}
}

func TestOldD058InkDissolverMillsEachOpponentOnAKinshipReveal(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.B12Push(g, me.ID, "Ink Dissolver", "Creature — Merfolk Wizard", oldD058Dissolver, 2, 1)
	before := opp.Library.Size()
	oldD058Upkeep(t, g, me, "Creature — Merfolk")
	effectstest.AnswerConfirmFor(t, g, me, true)
	effectstest.PassPriorityAroundTable(t, g)
	if got := before - opp.Library.Size(); got != 3 {
		t.Errorf("the opponent milled %d cards, want 3", got)
	}
}

func TestOldD058BorderguardEntersWithCountersAndLeavesTokens(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.B12Creature(g, me.ID, "Kithkin A", "Creature — Kithkin", 1, 1)
	effectstest.B12Creature(g, me.ID, "Kithkin B", "Creature — Kithkin Soldier", 1, 1)
	card := effectstest.PutInHand(me, game.Card{Name: "Kinsbaile Borderguard", TypeLine: "Creature — Kithkin Soldier", OracleID: oldD058Borderguard, Power: 1, Toughness: 1})
	if err := g.CastSpell(me.ID, card, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	var guard uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.OracleID == oldD058Borderguard {
			guard = c.InstanceID
		}
	}
	if guard == uuid.Nil {
		t.Fatal("the Borderguard did not enter")
	}
	if n := effectstest.FindBattlefieldCardByID(g, guard).Counters[game.CounterPlusOne]; n != 2 {
		t.Fatalf("Borderguard has %d +1/+1 counters with two other Kithkin, want 2", n)
	}
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(guard) })
	effectstest.PassPriorityAroundTable(t, g)
	n := 0
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == me.ID && effects.IsToken(c) && c.Name == "Kithkin Soldier" {
			n++
		}
	}
	if n != 2 {
		t.Errorf("%d Kithkin Soldier tokens, want 2 (one per counter)", n)
	}
}

func TestOldD058CrafterChampionsOrIsSacrificed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.CastCatalogSpell(t, g, "Lightning Crafter", "Creature — Goblin Shaman", oldD058Crafter, nil)
	effectstest.PassPriorityAroundTable(t, g)
	for _, c := range g.Battlefield.Cards {
		if c.OracleID == oldD058Crafter {
			t.Fatal("the Crafter stayed with no Goblin or Shaman to exile")
		}
	}

	g2 := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g2)
	me2 := g2.Seats[g2.Turn.ActiveSeat]
	shaman := effectstest.B12Creature(g2, me2.ID, "A Shaman", "Creature — Elf Shaman", 1, 1)
	effectstest.CastCatalogSpell(t, g2, "Lightning Crafter", "Creature — Goblin Shaman", oldD058Crafter, nil)
	effectstest.PassPriorityAroundTable(t, g2)
	p := effectstest.LatestChooseCardsFor(g2, me2.ID)
	if p == nil {
		t.Fatal("no champion prompt")
	}
	if err := g2.ResolveChooseCards(p.ID, me2.ID, []uuid.UUID{shaman}); err != nil {
		t.Fatalf("champion pick: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g2)
	if g2.Battlefield.Contains(shaman) {
		t.Error("the Shaman was not exiled")
	}
	found := false
	for _, c := range g2.Battlefield.Cards {
		if c.OracleID == oldD058Crafter {
			found = true
		}
	}
	if !found {
		t.Error("the Crafter was sacrificed despite championing a Shaman")
	}
	_ = me
}

func TestOldD058LuminescentRainGainsTwoPerPermanentOfTheType(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.B12Creature(g, me.ID, "Elf A", "Creature — Elf Warrior", 1, 1)
	effectstest.B12Creature(g, me.ID, "Elf B", "Creature — Elf Druid", 1, 1)
	effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 1, 1)
	life := me.Life
	effectstest.CastCatalogSpell(t, g, "Luminescent Rain", "Instant", oldD058Rain, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerCreatureType(t, g, me.ID, "Elf")
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+4 {
		t.Errorf("life %d, want %d (two Elves)", me.Life, life+4)
	}
}

func TestOldD058DoyenReflectsDamageToAnArcherAndPumpsOthers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.B12Push(g, me.ID, "Greatbow Doyen", "Creature — Elf Archer", oldD058Doyen, 2, 4)
	archer := effectstest.B12Creature(g, me.ID, "Archer", "Creature — Human Archer", 2, 2)
	victim := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 5)
	g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked() })
	if eff := effectstest.FindBattlefieldCardByID(g, archer).Effective(); eff.Power != 3 {
		t.Errorf("the other Archer has power %d, want 3", eff.Power)
	}
	life := opp.Life
	effectstest.DealNoncombatDamage(g, me.ID, archer, victim)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-2 {
		t.Errorf("the creature's controller is at %d, want %d", opp.Life, life-2)
	}
}

func TestOldD058HostileRealmLetsTheLandStopABlocker(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	land := effectstest.BlbB1Push(g, me.ID, "Mountain", "Basic Land — Mountain", "", 0, 0)
	blocker := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Hostile Realm", "Enchantment — Aura", oldD058Realm, effectstest.CardRefs(land))
	effectstest.PassPriorityAroundTable(t, g)
	if err := g.ActivateCatalogAbility(me.ID, land, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(blocker)}); err != nil {
		t.Fatalf("granted ability: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if tapped, _ := effectstest.BattlefieldCardTapped(g, land); !tapped {
		t.Error("the land did not tap")
	}
}

func TestOldD058InspiredSpriteLoots(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	sprite := effectstest.B12Push(g, me.ID, "Inspired Sprite", "Creature — Faerie Wizard", oldD058Sprite, 2, 2)
	effectstest.SeedLibraryTop(me, "Drawn", "Creature — Bear", "{G}")
	hand := me.Hand.Size()
	if err := g.ActivateCatalogAbility(me.ID, sprite, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand+1 {
		t.Errorf("hand %d after the draw, want %d (the discard is still pending)", me.Hand.Size(), hand+1)
	}
}

func TestOldD058GrimoireThiefExilesOnTapAndCountersNamedSpells(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	thief := effectstest.B12Push(g, me.ID, "Grimoire Thief", "Creature — Merfolk Rogue", oldD058Thief, 2, 2)
	effectstest.SeedLibraryTop(opp, "Named Bear", "Creature — Bear", "{1}{G}")
	effectstest.SeedLibraryTop(opp, "Filler B", "Creature — Bear", "{1}{G}")
	effectstest.SeedLibraryTop(opp, "Filler A", "Creature — Bear", "{1}{G}")
	before := opp.Library.Size()
	g.WithWriteLock(func() { _ = g.TapTargetForEffect(thief) })
	effectstest.AnswerTriggerTargets2(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if got := before - opp.Library.Size(); got != 3 {
		t.Fatalf("%d cards left the opponent's library, want 3", got)
	}
	// An opposing spell with an exiled card's name is on the stack: the Thief's second ability counters it.
	bear := effectstest.HandCardAtMain(t, g, "Named Bear", "Creature — Bear", "")
	if err := g.CastSpell(me.ID, bear, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.FloatMana(t, g, me, "{U}")
	if err := g.ActivateCatalogAbility(me.ID, thief, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bear) {
		t.Error("the spell with an exiled card's name resolved")
	}
	if g.Battlefield.Contains(thief) {
		t.Error("the Thief was not sacrificed")
	}
}

func TestOldD058KnowledgeExploitationCastsAnOpponentsInstantFree(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	instant := effectstest.SeedLibraryTop(opp, "Opposing Bolt", "Instant", "{R}")
	effectstest.SeedLibraryTop(opp, "Filler", "Creature — Bear", "{1}{G}")
	effectstest.CastCatalogSpell(t, g, "Knowledge Exploitation", "Kindred Sorcery — Rogue", oldD058Exploit,
		[]game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerSearchByID(t, g, me.ID, instant)
	effectstest.MustResolutionCastOffer(t, g, me.ID, game.MayCastKeywordFreeCast, instant)
	if err := effectstest.CastThroughResolutionCast(t, g, me.ID, instant, game.CastSpellParams{
		Strict: true, AlternativeCost: game.AltCostKeyGrantedCost,
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}},
	}); err != nil {
		t.Fatalf("casting the found card: %v", err)
	}
	if !g.Stack.Contains(instant) {
		t.Error("the opponent's instant is not on the stack")
	}
}
