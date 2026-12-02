package testso

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// old_d120_cards_test.go — Champions of Kamigawa, gap batch d120 (#5603). Each
// test plays the real catalog entry and asserts what its text says.

const (
	oldD120Unspeakable = "64e413c9-96e5-43c3-a182-84d53fef4327"
	oldD120Thousand    = "2f3bd1fc-387e-41b7-b19b-62dd9fbe2d10"
	oldD120TideOfWar   = "cb14b713-55e9-40cb-b769-6abe8e359580"
	oldD120Garden      = "d9dfef08-b824-4d56-a0e9-3dcefb7e4612"
	oldD120UbaMask     = "766c644c-04fe-4b01-93dd-09a50d78d01f"
	oldD120Blizzard    = "3066802a-35d0-4e07-99e2-b495398d88b6"
	oldD120Untaidake   = "362f25a6-01ff-4c53-be52-c6346a9b0065"
	oldD120Vigilance   = "70570170-be76-4c56-9151-c4b6e253f462"
	oldD120Ogre        = "30b54308-73c7-4352-a62c-10f69ab6ff22"
	oldD120VineKami    = "e77923b9-7c72-4cc3-96dd-084908593a98"
)

func TestOldD120EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldD120Unspeakable: "The Unspeakable", oldD120Thousand: "Thousand-legged Kami", oldD120TideOfWar: "Tide of War",
		oldD120Garden: "Tranquil Garden", oldD120UbaMask: "Uba Mask", oldD120Blizzard: "Unearthly Blizzard",
		oldD120Untaidake: "Untaidake, the Cloud Keeper", oldD120Vigilance: "Vigilance", oldD120Ogre: "Villainous Ogre",
		oldD120VineKami: "Vine Kami",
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

func TestOldD120UnspeakableReturnsAnArcaneCardOnCombatDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	big := effectstest.PushCatalogPermanent(g, me.ID, "The Unspeakable", "Legendary Creature — Spirit", oldD120Unspeakable, false)
	for _, kw := range []string{"flying", "trample"} {
		if !effectstest.HasKeywordOnBattlefield(t, g, big, kw) {
			t.Errorf("no %s", kw)
		}
	}
	arcane, plain := uuid.New(), uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: arcane, Name: "Arcane One", TypeLine: "Sorcery — Arcane", Owner: me.ID, Controller: me.ID})
	me.Graveyard.PushTop(game.Card{InstanceID: plain, Name: "Plain One", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	effectstest.DealCombatDamageToPlayer(g, big, opp.ID, 6)
	p := effectstest.PassUntilPickTarget(t, g, me.ID)
	if p == nil || !effectstest.HasID(p.PickTargetCards, arcane) || effectstest.HasID(p.PickTargetCards, plain) {
		t.Fatalf("the trigger offers %v, want only the Arcane card", p)
	}
	effectstest.PickCard(t, g, me.ID, arcane)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(arcane) || me.Hand.Contains(plain) {
		t.Error("the Arcane card did not return to hand")
	}
}

func TestOldD120KamiSoulshiftAndKeywords(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	vine := effectstest.PushCatalogPermanent(g, me.ID, "Vine Kami", "Creature — Spirit", oldD120VineKami, false)
	if !effectstest.HasKeywordOnBattlefield(t, g, vine, "menace") {
		t.Error("Vine Kami lacks menace")
	}
	fits, tooBig := uuid.New(), uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: fits, Name: "Fits", TypeLine: "Creature — Spirit", ManaCost: effectstest.ChkB1GenericCost(6), Owner: me.ID, Controller: me.ID})
	me.Graveyard.PushTop(game.Card{InstanceID: tooBig, Name: "Too Big", TypeLine: "Creature — Spirit", ManaCost: effectstest.ChkB1GenericCost(7), Owner: me.ID, Controller: me.ID})
	effectstest.KillCreature(t, g, me.ID, vine)
	p := effectstest.PassUntilPickTarget(t, g, me.ID)
	if p == nil || !effectstest.HasID(p.PickTargetCards, fits) || effectstest.HasID(p.PickTargetCards, tooBig) {
		t.Fatalf("soulshift 6 offers %v", p)
	}
	thousand, _ := effects.Lookup(oldD120Thousand)
	if len(thousand.Triggered) != 1 {
		t.Errorf("Thousand-legged Kami has %d triggers, want its soulshift", len(thousand.Triggered))
	}
}

func TestOldD120TranquilGardenTapsForColourAndSitsOutAnUntap(t *testing.T) {
	spec, _ := effects.Lookup(oldD120Garden)
	if len(spec.ManaAbilities) != 2 || spec.ManaAbilities[1].Rider == nil {
		t.Fatalf("Tranquil Garden has %d mana abilities, the second with its untap rider: %+v", len(spec.ManaAbilities), spec.ManaAbilities)
	}
	if spec.ManaAbilities[1].Produced != "{G|W}" {
		t.Errorf("the coloured ability adds %s, want {G|W}", spec.ManaAbilities[1].Produced)
	}
}

func TestOldD120UntaidakeEntersTappedAndPaysLifeForLegendaryMana(t *testing.T) {
	spec, _ := effects.Lookup(oldD120Untaidake)
	if len(spec.ManaAbilities) != 1 {
		t.Fatalf("Untaidake has %d mana abilities", len(spec.ManaAbilities))
	}
	ma := spec.ManaAbilities[0]
	if ma.Produced != "{C}{C}" || ma.Cost.Life != 2 || !ma.Cost.Tap || len(ma.Restrictions) != 2 {
		t.Errorf("Untaidake's mana ability is %+v", ma)
	}
	if len(spec.Replacements) != 1 || !spec.Replacements[0].SelfEntersTapped {
		t.Error("Untaidake does not enter tapped")
	}
}

func TestOldD120VigilanceGrantsVigilance(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.AuraBear(g, me.ID)
	effectstest.AuraCast(t, g, "Vigilance", oldD120Vigilance, bear)
	if !effectstest.HasKeywordOnBattlefield(t, g, bear, "vigilance") {
		t.Error("the enchanted creature lacks vigilance")
	}
}

func TestOldD120UnearthlyBlizzardStopsUpToThreeBlockers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.AdvanceToMain(t, g)
	a := effectstest.B12Creature(g, opp.ID, "A", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, opp.ID, "B", "Creature — Bear", 2, 2)
	free := effectstest.B12Creature(g, opp.ID, "Free", "Creature — Bear", 2, 2)
	attacker := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Unearthly Blizzard", "Sorcery — Arcane", oldD120Blizzard, effectstest.CardTargets(a, b))
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(attacker, opp.ID); err != nil {
		t.Fatal(err)
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(a, attacker); err == nil {
		t.Error("a targeted creature blocked")
	}
	if err := g.DeclareBlocker(free, attacker); err != nil {
		t.Errorf("the untargeted creature could not block: %v", err)
	}
}

func TestOldD120VillainousOgreCantBlockAndRegeneratesWithADemon(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.AdvanceToMain(t, g)
	ogre := effectstest.B12Push(g, me.ID, "Villainous Ogre", "Creature — Ogre Warrior", oldD120Ogre, 3, 2)
	grants := func() int {
		c, _ := effectstest.BattlefieldCard(g, ogre)
		return len(c.Effective().GrantedAbilities)
	}
	if grants() != 0 {
		t.Error("the Ogre has the regeneration ability without a Demon")
	}
	effectstest.B12Creature(g, me.ID, "A Demon", "Creature — Demon", 1, 1)
	g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked() })
	if grants() == 0 {
		t.Error("the Ogre lacks the regeneration ability with a Demon")
	}
	// It can't block.
	attacker := effectstest.B12Creature(g, opp.ID, "Attacker", "Creature — Bear", 2, 2)
	_ = attacker
	if r := effectstest.AuraRestrictions(t, g, ogre); r&game.CantBlock == 0 {
		t.Error("the Ogre can block")
	}
}

func TestOldD120UbaMaskExilesADrawFaceUpAndLetsThemPlayIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Uba Mask", "Artifact", oldD120UbaMask, false)
	top := uuid.New()
	me.Library.PushTop(game.Card{InstanceID: top, Name: "Top Card", TypeLine: "Instant", ManaCost: "{0}", Owner: me.ID, Controller: me.ID})
	hand := me.Hand.Size()
	g.WithWriteLock(func() {
		if err := g.DrawNForEffect(me.ID, 1); err != nil {
			t.Fatalf("draw: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand {
		t.Errorf("hand %d → %d, the draw should have been replaced", hand, me.Hand.Size())
	}
	if z := g.FindCardZoneForEffect(top); z == nil || z.Kind != game.ZoneExile {
		t.Errorf("the top card is in %v, want exile", z)
	}
	if err := g.CastSpell(me.ID, top, game.CastSpellParams{FromZone: "exile"}); err != nil {
		t.Errorf("the exiled spell could not be cast: %v", err)
	}
}

func TestOldD120TideOfWarSacrificesBlockersOrBlockedByTheFlip(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Tide of War", "Enchantment", oldD120TideOfWar, false)
	attacker := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 2, 2)
	blocker := effectstest.B12Creature(g, opp.ID, "Blocker", "Creature — Bear", 2, 2)
	bystander := effectstest.B12Creature(g, opp.ID, "Bystander", "Creature — Bear", 2, 2)
	effectstest.Pr7aBlockedCombat(t, g, opp.ID, attacker, blocker)
	effectstest.LockInBlocks(t, g)
	for i := 0; i < 6 && effectstest.LatestChoiceOfKind(g, game.PendingChoiceCoinCall) == nil; i++ {
		effectstest.PassPriorityAroundTable(t, g)
	}
	ask := effectstest.LatestChoiceOfKind(g, game.PendingChoiceCoinCall)
	if ask == nil {
		t.Fatal("no coin was flipped for the block")
	}
	if err := g.ResolveCoinCall(ask.ID, me.ID, "heads"); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	attackerGone, blockerGone := !g.Battlefield.Contains(attacker), !g.Battlefield.Contains(blocker)
	if attackerGone == blockerGone {
		t.Errorf("attacker gone %v, blocker gone %v: exactly one side should have been sacrificed", attackerGone, blockerGone)
	}
	if !g.Battlefield.Contains(bystander) {
		t.Error("a creature that did not block was sacrificed")
	}
}
