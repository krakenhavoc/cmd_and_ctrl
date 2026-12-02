package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d067_test.go — GAP5 batch d067 (Darksteel, #5605): each test plays
// the real catalog entry through the real cast, activation and trigger paths.
// Serum Powder was already on develop and is not part of this batch.

const (
	oldD067Behemoth = "799f31fc-3b6f-419a-8e70-b41c8e97f000"
	oldD067Ceremony = "ddd97b56-a80f-4515-9883-ae5fc1de0c5d"
	oldD067Reshape  = "42a3855d-25ab-45b3-9e5d-9a0f3da35a05"
	oldD067Scrounge = "e6f0d7a9-41bd-4297-a07a-b81554a30262"
	oldD067Shield   = "4fdd570f-dbe0-486f-9843-f77f80956307"
	oldD067Shroud   = "dbc2b0f9-73e8-41b7-9d64-07f86fbc5d6c"
	oldD067Binder   = "da50989e-4fd4-4353-afd5-9c1354330ec2"
	oldD067Spincr   = "1932a19a-0c2b-4d16-a2ba-34ed136d8e70"
	oldD067Stand    = "54bfd255-cce6-4c67-8a18-2bc01400f4b6"
)

func TestOldD067CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldD067Behemoth: "Quicksilver Behemoth", oldD067Ceremony: "Rebuking Ceremony", oldD067Reshape: "Reshape",
		oldD067Scrounge: "Scrounge", oldD067Shield: "Shield of Kaldra", oldD067Shroud: "Specter's Shroud",
		oldD067Binder: "Spellbinder", oldD067Spincr: "Spincrusher", oldD067Stand: "Stand Together",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

// --- Shield of Kaldra ---

func TestOldD067ShieldOfKaldraGrantsIndestructibleToItsHostAndTheKaldraEquipment(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	shield := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Shield of Kaldra", OracleID: oldD067Shield, TypeLine: "Legendary Artifact — Equipment"})
	sword := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Sword of Kaldra", TypeLine: "Legendary Artifact — Equipment"})
	helm := effectstest.ApaPush(g, g.Seats[1].ID, g.Seats[1].ID, game.Card{Name: "Helm of Kaldra", TypeLine: "Legendary Artifact — Equipment"})
	other := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Bonesplitter", TypeLine: "Artifact — Equipment"})
	notGear := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Sword of Kaldra", TypeLine: "Artifact"})
	bearer := effectstest.ApaPush(g, me.ID, me.ID, effectstest.ApaCreature("Bearer", "", 2, 2))
	if effectstest.HasEffectiveKeyword(t, g, bearer, "indestructible") {
		t.Fatal("the creature is indestructible before it is equipped")
	}
	effectstest.ApaMana(me, "C", "C", "C", "C")
	effectstest.ApaActivate(t, g, me, shield, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bearer)})
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasEffectiveKeyword(t, g, bearer, "indestructible") {
		t.Error("the equipped creature is not indestructible")
	}
	for name, id := range map[string]uuid.UUID{"the Shield": shield, "a Sword of Kaldra": sword, "an opponent's Helm of Kaldra": helm} {
		if !effectstest.HasEffectiveKeyword(t, g, id, "indestructible") {
			t.Errorf("%s is not indestructible", name)
		}
	}
	if effectstest.HasEffectiveKeyword(t, g, other, "indestructible") {
		t.Error("an Equipment with another name is indestructible")
	}
	if effectstest.HasEffectiveKeyword(t, g, notGear, "indestructible") {
		t.Error("a non-Equipment permanent named Sword of Kaldra is indestructible")
	}
}

// --- Specter's Shroud ---

func TestOldD067SpectersShroudPumpsAndMakesTheDamagedPlayerDiscard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	opp.Hand.Cards = nil
	keep := effectstest.PushCatalogHandCard(opp, "Keep", "Sorcery", "")
	pitch := effectstest.PushCatalogHandCard(opp, "Pitch", "Sorcery", "")
	shroud := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Specter's Shroud", OracleID: oldD067Shroud, TypeLine: "Artifact — Equipment"})
	bearer := effectstest.ApaPush(g, me.ID, me.ID, effectstest.ApaCreature("Bearer", "", 2, 2))
	effectstest.ApaMana(me, "C")
	effectstest.ApaActivate(t, g, me, shroud, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bearer)})
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.EffectivePower(t, g, bearer); p != 3 {
		t.Fatalf("the equipped creature has power %d, want 3", p)
	}
	effectstest.AttackWith(t, g, opp.ID, bearer)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerDiscard(t, g, opp.ID, pitch)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != 37 {
		t.Errorf("the opponent is at %d, want 37", opp.Life)
	}
	if !opp.Graveyard.Contains(pitch) || !opp.Hand.Contains(keep) || len(opp.Hand.Cards) != 1 {
		t.Error("the damaged player did not discard the card they chose")
	}
}

// --- Spellbinder ---

func TestOldD067SpellbinderImprintsAnInstantAndCastsACopyOnCombatDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	bolt := effectstest.PushCatalogHandCard(me, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle)
	sorcery := effectstest.PushCatalogHandCard(me, "A Sorcery", "Sorcery", "")
	binder := effectstest.CastCatalogSpell(t, g, "Spellbinder", "Artifact — Equipment", oldD067Binder, nil)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no imprint prompt")
	}
	if len(c.ChooseCards) != 1 || c.ChooseCards[0] != bolt {
		t.Errorf("the imprint offers %v, want only the instant card (not the sorcery %v)", c.ChooseCards, sorcery)
	}
	effectstest.AnswerChooseCards(t, g, me.ID, bolt)
	if !effectstest.InExile(g, bolt) {
		t.Fatal("the imprinted card is not in exile")
	}
	bearer := effectstest.ApaPush(g, me.ID, me.ID, effectstest.ApaCreature("Bearer", "", 2, 2))
	effectstest.ApaMana(me, "C", "C", "C", "C")
	effectstest.ApaActivate(t, g, me, binder, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bearer)})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AttackWith(t, g, opp.ID, bearer)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != 38 {
		t.Fatalf("the opponent is at %d after combat damage, want 38", opp.Life)
	}
	cp := effectstest.CopyOf(t, g, "Lightning Bolt")
	if err := effectstest.CastCopy(g, me.ID, cp.InstanceID, true, effectstest.PlayerTarget(opp.ID)); err != nil {
		t.Fatalf("casting the copy free: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != 35 {
		t.Errorf("the opponent is at %d, want the copied Bolt to deal 3 (35)", opp.Life)
	}
	if !effectstest.InExile(g, bolt) {
		t.Error("the imprinted card left exile")
	}
}

// --- Quicksilver Behemoth ---

func TestOldD067BehemothCostsOneLessPerArtifactAndReturnsAfterAttacking(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	for i := 0; i < 3; i++ {
		effectstest.B12Permanent(g, me.ID, "Rock", "Artifact")
	}
	// {6}{U} less three is {3}{U}: three generic is not enough, four is.
	effectstest.FloatForTest(g, me, "CCU")
	short := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: short, Name: "Quicksilver Behemoth", TypeLine: "Creature — Beast", ManaCost: "{6}{U}", OracleID: oldD067Behemoth, Power: 4, Toughness: 5, Owner: me.ID, Controller: me.ID})
	})
	if err := g.CastSpell(me.ID, short, game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("the Behemoth was cast for {2}{U} with three artifacts")
	}
	effectstest.FloatForTest(g, me, "C")
	if err := g.CastSpell(me.ID, short, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("the Behemoth was not castable for {3}{U} with three artifacts: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(short) {
		t.Fatal("the Behemoth did not enter")
	}
	// Attacking: it returns to its owner's hand at end of combat.
	beast := effectstest.B12Push(g, me.ID, "Quicksilver Behemoth", "Creature — Beast", oldD067Behemoth, 4, 5)
	effectstest.AttackWith(t, g, opp.ID, beast)
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(beast) || !me.Hand.Contains(beast) {
		t.Error("the Behemoth that attacked did not return to its owner's hand at end of combat")
	}
	if !g.Battlefield.Contains(short) {
		t.Error("the Behemoth that did not attack left the battlefield")
	}
}

func TestOldD067BehemothReturnsAfterBlocking(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	attacker := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	beast := effectstest.B12Push(g, opp.ID, "Quicksilver Behemoth", "Creature — Beast", oldD067Behemoth, 4, 5)
	effectstest.Mrd3BlockedBy(t, g, opp.ID, attacker, beast)
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(beast) || !opp.Hand.Contains(beast) {
		t.Error("the Behemoth that blocked did not return to its owner's hand at end of combat")
	}
}

// --- Spincrusher ---

func TestOldD067SpincrusherGrowsWhenItBlocksAndSpendsACounterToBeUnblockable(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	attacker := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	crusher := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Spincrusher", OracleID: oldD067Spincr,
		TypeLine: "Artifact Creature — Construct", Power: 0, Toughness: 2, Owner: opp.ID, Controller: opp.ID})
	effectstest.Mrd3BlockedBy(t, g, opp.ID, attacker, crusher)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountersOn(g, crusher, "+1/+1"); got != 1 {
		t.Errorf("%d +1/+1 counters after blocking, want 1", got)
	}
}

func TestOldD067SpincrusherCantBeBlockedAfterRemovingACounter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	crusher := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Spincrusher", OracleID: oldD067Spincr,
		TypeLine: "Artifact Creature — Construct", Power: 0, Toughness: 2, Owner: me.ID, Controller: me.ID})
	wall := effectstest.B12Creature(g, opp.ID, "Wall", "Creature — Wall", 0, 5)
	if err := g.ActivateCatalogAbility(me.ID, crusher, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("the ability was activated with no +1/+1 counter to remove")
	}
	effectstest.PutCounters(t, g, crusher, "+1/+1", 1)
	effectstest.ApaActivate(t, g, me, crusher, 0, game.ActivateAbilityParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountersOn(g, crusher, "+1/+1"); got != 0 {
		t.Errorf("%d counters left, want 0", got)
	}
	effectstest.DeclareAttack(t, g, opp.ID, crusher)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(wall, crusher); err == nil {
		t.Error("a creature blocked the Spincrusher after it became unblockable")
	}
}

// --- Stand Together ---

func TestOldD067StandTogetherPutsTwoCountersOnEachOfTwoDifferentCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	a := effectstest.B12Creature(g, me.ID, "Bear A", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, opp.ID, "Bear B", "Creature — Bear", 2, 2)
	if err := effectstest.CastCatalogSpellErr(t, g, "Stand Together", "Instant", oldD067Stand, effectstest.CardRefs(a, a)); err == nil {
		t.Fatal("the same creature was chosen for both clauses")
	}
	effectstest.CastCatalogSpell(t, g, "Stand Together", "Instant", oldD067Stand, effectstest.CardRefs(a, b))
	effectstest.PassPriorityAroundTable(t, g)
	for name, id := range map[string]uuid.UUID{"A": a, "B": b} {
		if got := effectstest.CountersOn(g, id, "+1/+1"); got != 2 {
			t.Errorf("creature %s has %d counters, want 2", name, got)
		}
	}
}

// --- Rebuking Ceremony ---

func TestOldD067RebukingCeremonyPutsTwoArtifactsOnTopOfTheirOwnersLibraries(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := effectstest.B12Permanent(g, me.ID, "My Rock", "Artifact")
	theirs := effectstest.B12Permanent(g, opp.ID, "Their Rock", "Artifact")
	creature := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	if err := effectstest.CastCatalogSpellErr(t, g, "Rebuking Ceremony", "Sorcery", oldD067Ceremony, effectstest.CardRefs(mine, creature)); err == nil {
		t.Fatal("a nonartifact creature was a legal target")
	}
	effectstest.CastCatalogSpell(t, g, "Rebuking Ceremony", "Sorcery", oldD067Ceremony, effectstest.CardRefs(mine, theirs))
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(mine) || g.Battlefield.Contains(theirs) {
		t.Fatal("an artifact is still on the battlefield")
	}
	if top, err := me.Library.Top(); err != nil || top.InstanceID != mine {
		t.Error("my artifact is not on top of my library")
	}
	if top, err := opp.Library.Top(); err != nil || top.InstanceID != theirs {
		t.Error("their artifact is not on top of their library")
	}
}

// --- Reshape ---

func TestOldD067ReshapeSacrificesAnArtifactAndFetchesOneOfValueXOrLess(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	fodder := effectstest.B12Permanent(g, me.ID, "Fodder", "Artifact")
	cheap := effectstest.PushLibraryCardForTest(me, game.Card{Name: "Cheap Rock", TypeLine: "Artifact", ManaCost: "{2}"})
	dear := effectstest.PushLibraryCardForTest(me, game.Card{Name: "Dear Rock", TypeLine: "Artifact", ManaCost: "{5}"})
	effectstest.FloatForTest(g, me, "CCCUU")
	effectstest.CastFromHandForTest(t, g, me, "Reshape", "Sorcery", "{X}{U}{U}", oldD067Reshape,
		game.CastSpellParams{Strict: true, XValue: 3, SacrificeIDs: []uuid.UUID{fodder}})
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.SearchChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no search prompt")
	}
	offered := map[uuid.UUID]bool{}
	for _, id := range c.SearchCards {
		offered[id] = true
	}
	if !offered[cheap] || offered[dear] {
		t.Errorf("the search offers %v, want only the mana value 2 artifact", c.SearchCards)
	}
	effectstest.AnswerSearchByID(t, g, me.ID, cheap)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(fodder) {
		t.Error("the artifact was not sacrificed")
	}
	if !g.Battlefield.Contains(cheap) {
		t.Error("the artifact of mana value 2 was not put onto the battlefield with X = 3")
	}
	if g.Battlefield.Contains(dear) {
		t.Error("an artifact of mana value 5 was fetched with X = 3")
	}
}

// --- Scrounge ---

func TestOldD067ScroungeLetsTheOpponentChooseWhichArtifactYouTake(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	good := effectstest.PushGraveyardPermanent(opp, "Good Rock", "Artifact", "{4}")
	bad := effectstest.PushGraveyardPermanent(opp, "Bad Rock", "Artifact", "{1}")
	bear := effectstest.PushGraveyardPermanent(opp, "Bear", "Creature — Bear", "{2}")
	effectstest.CastCatalogSpell(t, g, "Scrounge", "Sorcery", oldD067Scrounge, []game.TargetRef{effectstest.PlayerTarget(opp.ID)})
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.ChooseCardsChoiceFor(g, opp.ID)
	if c == nil {
		t.Fatal("the opponent was not asked to choose")
	}
	offered := map[uuid.UUID]bool{}
	for _, id := range c.ChooseCards {
		offered[id] = true
	}
	if !offered[good] || !offered[bad] || offered[bear] {
		t.Errorf("the opponent is offered %v, want the two artifact cards only", c.ChooseCards)
	}
	effectstest.AnswerChooseCards(t, g, opp.ID, bad)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(bad) {
		t.Fatal("the chosen artifact did not enter the battlefield")
	}
	if got := effectstest.ApaLive(g, bad).Controller; got != me.ID {
		t.Errorf("the artifact is controlled by %v, want the caster", got)
	}
	if !opp.Graveyard.Contains(good) {
		t.Error("the artifact that was not chosen left the graveyard")
	}
}
