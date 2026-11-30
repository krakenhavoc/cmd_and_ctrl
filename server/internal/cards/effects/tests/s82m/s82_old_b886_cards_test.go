package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b886_cards_test.go — Antiquities, counters and life, batch 886 (#5640, S82 OLD). Every test plays
// the real catalog entry through the engine.

const (
	oldB886Coffin     = "05f20087-416f-4928-a0ab-6d0d2ca2ad05"
	oldB886Druid      = "0d292575-c4ff-427a-953a-abc89e40caa6"
	oldB886Transmog   = "1a8072c9-e2b8-4173-af88-ed0dd64d10fe"
	oldB886Avian      = "3d5b71d4-ed5e-4c6d-be70-bebbb1475257"
	oldB886Weaponsmth = "a3541870-3dc9-4571-be98-c0a2b6c468fb"
	oldB886Tablet     = "691896d7-9894-4845-be1d-08b053897fdb"
	oldB886Powerleech = "877d42be-f74d-4521-87b7-bb59824d0acc"
	oldB886Bronze     = "a1ab033f-9605-4ca2-a98b-c0b2e1599609"
	oldB886Polarity   = "c7076e2c-81f1-44ad-a4dd-45a01802d364"
	oldB886Chalice    = "fde25440-1810-46ba-a112-b54091593b66"
)

func TestOldB886CardsAreRegisteredAndWhole(t *testing.T) {
	for oracle, name := range map[string]string{
		oldB886Coffin: "Tawnos's Coffin", oldB886Druid: "Citanul Druid", oldB886Transmog: "Ashnod's Transmogrant",
		oldB886Avian: "Clockwork Avian", oldB886Weaponsmth: "Dwarven Weaponsmith", oldB886Tablet: "Tablet of Epityr",
		oldB886Powerleech: "Powerleech", oldB886Bronze: "Bronze Tablet", oldB886Polarity: "Reverse Polarity",
		oldB886Chalice: "Urza's Chalice",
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

func oldB886Card(g *game.Game, id uuid.UUID) game.Card {
	c, _ := g.LookupCardForEffect(id)
	return c
}

func oldB886Edit(g *game.Game, id uuid.UUID, edit func(c *game.Card)) {
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == id {
				edit(&g.Battlefield.Cards[i])
			}
		}
	})
}

// Citanul Druid: +1/+1 counter for each artifact spell an opponent casts, none for its controller's.
func TestOldB886CitanulDruidCountsOpponentArtifactSpells(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	druid := effectstest.B12Push(g, opp.ID, "Citanul Druid", "Creature — Human Druid", oldB886Druid, 1, 1)
	mine := effectstest.B12Push(g, me.ID, "Citanul Druid", "Creature — Human Druid", oldB886Druid, 1, 1)
	effectstest.CastCatalogSpell(t, g, "Rock", "Artifact", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CounterCount(g, druid, game.CounterPlusOne); n != 1 {
		t.Errorf("the opponent's Druid has %d counters, want 1", n)
	}
	if n := effectstest.CounterCount(g, mine, game.CounterPlusOne); n != 0 {
		t.Errorf("the caster's own Druid has %d counters, want 0", n)
	}
	effectstest.CastCatalogSpell(t, g, "Bear", "Creature — Bear", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CounterCount(g, druid, game.CounterPlusOne); n != 1 {
		t.Errorf("a creature spell gave the Druid a counter: %d", n)
	}
}

// Ashnod's Transmogrant: counter and artifact type on a nonartifact creature; an artifact creature is refused.
func TestOldB886AshnodsTransmogrant(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.ToMainForCost(t, g)
	tm := effectstest.PushArtifactToBattlefieldForTest(g, me.ID, "Ashnod's Transmogrant", "Artifact", oldB886Transmog)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	golem := effectstest.B12Creature(g, me.ID, "Golem", "Artifact Creature — Golem", 3, 3)
	if err := g.ActivateCatalogAbility(me.ID, tm, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(golem)}); err == nil {
		t.Fatal("targeted an artifact creature")
	}
	if err := g.ActivateCatalogAbility(me.ID, tm, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(tm) {
		t.Error("the Transmogrant was not sacrificed")
	}
	if n := effectstest.CounterCount(g, bear, game.CounterPlusOne); n != 1 {
		t.Errorf("the Bear has %d +1/+1 counters, want 1", n)
	}
	c := oldB886Card(g, bear)
	if !c.HasCardType("artifact") || !c.HasCardType("creature") {
		t.Errorf("the Bear is not an artifact creature now: %q", c.TypeLine)
	}
}

// Clockwork Avian: four +1/+0 counters on entering, flying, one less after it attacks.
func TestOldB886ClockworkAvianEntersWithFourCountersAndLosesOneAfterAttacking(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	c := game.NewCard("Clockwork Avian", me.ID)
	c.TypeLine, c.OracleID, c.Power, c.Toughness = "Artifact Creature — Bird", oldB886Avian, 0, 4
	me.Hand.PushTop(c)
	var id uuid.UUID
	g.WithWriteLock(func() {
		var err error
		id, err = g.PutFromHandOntoBattlefieldForEffect(c.InstanceID, game.HandEntryOptions{Controller: me.ID})
		if err != nil {
			t.Fatal(err)
		}
	})
	g.RunStateChecksForTest()
	effectstest.FindBattlefieldCardForTest(g, id).SummonedThisTurn = false
	if n := effectstest.CounterCount(g, id, "+1/+0"); n != 4 {
		t.Fatalf("entered with %d +1/+0 counters, want 4", n)
	}
	if spec, _ := effects.Lookup(oldB886Avian); len(spec.PrintedKeywords) != 1 || spec.PrintedKeywords[0] != "flying" || len(spec.BlockRules) != 0 {
		t.Errorf("keywords %v, block rules %d: want only flying", spec.PrintedKeywords, len(spec.BlockRules))
	}
	effectstest.DeclareAttack(t, g, opp.ID, id)
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CounterCount(g, id, "+1/+0"); n != 3 {
		t.Errorf("%d counters after attacking, want 3", n)
	}
}

// Dwarven Weaponsmith: {T}, sacrifice an artifact: a +1/+1 counter on target creature, in your upkeep only.
func TestOldB886DwarvenWeaponsmithWorksOnlyInYourUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[1]
	smith := effectstest.B12Push(g, me.ID, "Dwarven Weaponsmith", "Creature — Dwarf Artificer", oldB886Weaponsmth, 1, 1)
	rock := effectstest.PushArtifactToBattlefieldForTest(g, me.ID, "Rock", "Artifact", "")
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	params := game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear)}
	if err := g.ActivateCatalogAbility(me.ID, smith, 0, params); err == nil {
		t.Fatal("activated in another player's upkeep")
	}
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	params.SacrificeIDs = []uuid.UUID{rock}
	if err := g.ActivateCatalogAbility(me.ID, smith, 0, params); err != nil {
		t.Fatalf("activate in your upkeep: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CounterCount(g, bear, game.CounterPlusOne); n != 1 {
		t.Errorf("the Bear has %d counters, want 1", n)
	}
	if g.Battlefield.Contains(rock) {
		t.Error("the artifact was not sacrificed")
	}
}

// Tablet of Epityr and Urza's Chalice: pay {1} to gain 1 life; declining gains nothing.
func TestOldB886TabletOfEpityrGainsWhenYourArtifactDies(t *testing.T) {
	for _, pay := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.ToMainForCost(t, g)
		effectstest.PushArtifactToBattlefieldForTest(g, me.ID, "Tablet of Epityr", "Artifact", oldB886Tablet)
		mine := effectstest.PushArtifactToBattlefieldForTest(g, me.ID, "Rock", "Artifact", "")
		theirs := effectstest.PushArtifactToBattlefieldForTest(g, opp.ID, "Their Rock", "Artifact", "")
		life := me.Life
		g.WithWriteLock(func() { g.DestroyPermanentsForEffect([]uuid.UUID{theirs}) })
		effectstest.PassPriorityAroundTable(t, g)
		if effectstest.HasPayUnlessFor(g, me.ID) {
			t.Fatal("an opponent's artifact dying asked for a payment")
		}
		g.WithWriteLock(func() { g.DestroyPermanentsForEffect([]uuid.UUID{mine}) })
		effectstest.PassPriorityAroundTable(t, g)
		if !effectstest.HasPayUnlessFor(g, me.ID) {
			t.Fatal("no payment prompt for my artifact dying")
		}
		if pay {
			effectstest.FillPool(me, 1)
		}
		effectstest.AnswerPayUnless(t, g, me.ID, pay)
		effectstest.PassPriorityAroundTable(t, g)
		want := life
		if pay {
			want++
		}
		if me.Life != want {
			t.Errorf("paid %v: life %d, want %d", pay, me.Life, want)
		}
	}
}

func TestOldB886UrzasChaliceGainsOnAnyPlayersArtifactSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushArtifactToBattlefieldForTest(g, opp.ID, "Urza's Chalice", "Artifact", oldB886Chalice)
	life := opp.Life
	effectstest.CastCatalogSpell(t, g, "Rock", "Artifact", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasPayUnlessFor(g, opp.ID) {
		t.Fatalf("no payment prompt for the Chalice's controller (caster %s)", me.ID)
	}
	effectstest.FillPool(opp, 1)
	effectstest.AnswerPayUnless(t, g, opp.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life+1 {
		t.Errorf("life %d, want %d", opp.Life, life+1)
	}
	effectstest.CastCatalogSpell(t, g, "Bear", "Creature — Bear", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.HasPayUnlessFor(g, opp.ID) {
		t.Error("a creature spell asked for a payment")
	}
}

// Powerleech: an opponent's artifact tapping, or an opponent's ability without {T}, gains 1; neither for your own.
func TestOldB886Powerleech(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.ToMainForCost(t, g)
	effectstest.B12Push(g, opp.ID, "Powerleech", "Enchantment", oldB886Powerleech, 0, 0)
	theirs := effectstest.PushArtifactToBattlefieldForTest(g, me.ID, "Rock", "Artifact", "")
	ownRock := effectstest.PushArtifactToBattlefieldForTest(g, opp.ID, "Own Rock", "Artifact", "")
	life := opp.Life
	if err := g.TapTargetForEffect(ownRock); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life {
		t.Errorf("tapping Powerleech's controller's artifact gained %d", opp.Life-life)
	}
	if err := g.TapTargetForEffect(theirs); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life+1 {
		t.Errorf("an opposing artifact tapped: life %d, want %d", opp.Life, life+1)
	}
	// Transmogrant's cost has {T}: one gain, from the tap.
	tm := effectstest.PushArtifactToBattlefieldForTest(g, me.ID, "Ashnod's Transmogrant", "Artifact", oldB886Transmog)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	life = opp.Life
	if err := g.ActivateCatalogAbility(me.ID, tm, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life+1 {
		t.Errorf("an ability with {T}: life %d, want exactly %d", opp.Life, life+1)
	}
}

// Reverse Polarity: twice the damage dealt to you this turn by artifacts, and nothing for other sources.
func TestOldB886ReversePolarity(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.ToMainForCost(t, g)
	rock := effectstest.PushArtifactToBattlefieldForTest(g, opp.ID, "Pinger", "Artifact", "")
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		if err := g.DealDamageToPlayerForEffect(rock, me.ID, 3); err != nil {
			t.Fatal(err)
		}
		if err := g.DealDamageToPlayerForEffect(bear, me.ID, 2); err != nil {
			t.Fatal(err)
		}
	})
	life := me.Life
	card := effectstest.HandCardForTest(me, "Reverse Polarity", "Instant", oldB886Polarity)
	effectstest.FloatForTest(g, me, "WW")
	if err := g.CastSpell(me.ID, card, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+6 {
		t.Errorf("life %d, want %d (twice the 3 from the artifact)", me.Life, life+6)
	}
}

// Bronze Tablet: exiles itself and the target; the target's owner pays 10 life to send the Tablet to the
// graveyard, or else the owners swap.
func TestOldB886BronzeTabletPayOrSwapOwners(t *testing.T) {
	for _, pay := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.ToMainForCost(t, g)
		tablet := effectstest.PushArtifactToBattlefieldForTest(g, me.ID, "Bronze Tablet", "Artifact", oldB886Bronze)
		mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 1, 1)
		victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Bear", 2, 2)
		effectstest.FillPool(me, 4)
		if err := g.ActivateCatalogAbility(me.ID, tablet, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(mine)}); err == nil {
			t.Fatal("targeted a permanent I own")
		}
		if err := g.ActivateCatalogAbility(me.ID, tablet, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(victim)}); err != nil {
			t.Fatalf("activate: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if !effectstest.InExile(g, tablet) || !effectstest.InExile(g, victim) {
			t.Fatalf("exile: tablet %v, victim %v", effectstest.InExile(g, tablet), effectstest.InExile(g, victim))
		}
		if !effectstest.HasPayUnlessFor(g, opp.ID) {
			t.Fatal("the target's owner was not asked")
		}
		life := opp.Life
		effectstest.AnswerPayUnless(t, g, opp.ID, pay)
		tabletCard, _ := g.LookupCardForEffect(tablet)
		victimCard, _ := g.LookupCardForEffect(victim)
		if pay {
			if opp.Life != life-10 {
				t.Errorf("paid: life %d, want %d", opp.Life, life-10)
			}
			if effectstest.InExile(g, tablet) || !effectstest.InGraveyardOf(g, me.ID, tablet) {
				t.Error("the Tablet is not in its owner's graveyard")
			}
			if !effectstest.InExile(g, victim) || victimCard.Owner != opp.ID {
				t.Error("the other card should stay in exile with its owner")
			}
			continue
		}
		if opp.Life != life {
			t.Errorf("declined: life changed to %d", opp.Life)
		}
		if tabletCard.Owner != opp.ID || victimCard.Owner != me.ID || !effectstest.InExile(g, tablet) || !effectstest.InExile(g, victim) {
			t.Errorf("declined: the Tablet is owned by %v and the other card by %v", tabletCard.Owner, victimCard.Owner)
		}
	}
}

// Tawnos's Coffin: exile a creature and its Aura, and bring them back tapped with the noted counters,
// the Aura attached, when the Coffin untaps.
func TestOldB886TawnossCoffinReturnsTheCreatureWithCountersAndAuras(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.ToMainForCost(t, g)
	coffin := effectstest.PushArtifactToBattlefieldForTest(g, me.ID, "Tawnos's Coffin", "Artifact", oldB886Coffin)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	oldB886Edit(g, bear, func(c *game.Card) { c.Counters = map[string]int{game.CounterPlusOne: 2, "charge": 1} })
	aura := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Test Aura", TypeLine: "Enchantment — Aura", Owner: opp.ID, Controller: opp.ID,
	})
	oldB886Edit(g, aura, func(c *game.Card) { c.AttachedTo = game.TargetRef{Kind: game.TargetCard, ID: bear} })
	effectstest.FillPool(me, 3)
	if err := g.ActivateCatalogAbility(me.ID, coffin, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.InExile(g, bear) || !effectstest.InExile(g, aura) {
		t.Fatalf("exile: creature %v, Aura %v", effectstest.InExile(g, bear), effectstest.InExile(g, aura))
	}
	g.WithWriteLock(func() {
		if err := g.UntapTargetForEffect(coffin); err != nil {
			t.Fatal(err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	var back, auraBack *game.Card
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		switch c.Name {
		case "Bear":
			back = c
		case "Test Aura":
			auraBack = c
		}
	}
	if back == nil || auraBack == nil {
		t.Fatalf("not back: creature %v, Aura %v", back != nil, auraBack != nil)
	}
	if !back.Tapped || back.Counters[game.CounterPlusOne] != 2 || back.Counters["charge"] != 1 {
		t.Errorf("returned tapped=%v with counters %v, want tapped with 2 +1/+1 and 1 charge", back.Tapped, back.Counters)
	}
	if auraBack.AttachedTo.ID != back.InstanceID || auraBack.Controller != opp.ID {
		t.Errorf("the Aura is attached to %v under %v, want the returned creature under its owner", auraBack.AttachedTo.ID, auraBack.Controller)
	}
}

// Tawnos's Coffin: the exiled card also comes back if the Coffin leaves the battlefield.
func TestOldB886TawnossCoffinReturnsTheCreatureWhenItLeaves(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.ToMainForCost(t, g)
	coffin := effectstest.PushArtifactToBattlefieldForTest(g, me.ID, "Tawnos's Coffin", "Artifact", oldB886Coffin)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.FillPool(me, 3)
	if err := g.ActivateCatalogAbility(me.ID, coffin, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.InExile(g, bear) {
		t.Fatal("the creature was not exiled")
	}
	g.WithWriteLock(func() { g.DestroyPermanentsForEffect([]uuid.UUID{coffin}) })
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountBattlefieldByName(g, "Bear"); n != 1 {
		t.Errorf("%d Bears on the battlefield after the Coffin left, want 1", n)
	}
}
