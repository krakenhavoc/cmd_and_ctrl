package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d041_test.go — Onslaught gap batch d041 (#5610, S82): ten
// D cards. Each test plays the real catalog entry.

const (
	d041DauntingDefender   = "618f29e1-0ea0-4457-91a6-7210f7619c9a"
	d041DawningPurist      = "9e55cde0-16e6-4d32-8a37-1ef3dc812971"
	d041DeathMatch         = "68d11f97-da97-4738-bb3e-e6730bd014e8"
	d041DeathPulse         = "2227bab2-36a0-47f1-a797-7b82323eca9d"
	d041DefensiveManeuvers = "812701c3-c9b7-4877-bf2e-c37e0f551c45"
	d041DiscipleOfMalice   = "63d92baf-0007-4519-a5bc-d189448ea126"
	d041DispersingOrb      = "dabc4ba1-3f90-4cea-a737-d41537cce729"
	d041DisruptivePitmage  = "c7a60f81-f7cb-4fd7-b422-963290964069"
	d041DiveBomber         = "9c121cc4-1ef4-4b8c-bcb1-d3f56f576d84"
	d041DoomCannon         = "c761af28-d7d8-46d3-9bc7-1e44fdf6d0a0"
)

func TestD041CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d041DauntingDefender:   "Daunting Defender",
		d041DawningPurist:      "Dawning Purist",
		d041DeathMatch:         "Death Match",
		d041DeathPulse:         "Death Pulse",
		d041DefensiveManeuvers: "Defensive Maneuvers",
		d041DiscipleOfMalice:   "Disciple of Malice",
		d041DispersingOrb:      "Dispersing Orb",
		d041DisruptivePitmage:  "Disruptive Pitmage",
		d041DiveBomber:         "Dive Bomber",
		d041DoomCannon:         "Doom Cannon",
	} {
		def, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if def.Name != name || def.Completeness != effects.CompletenessFull {
			t.Errorf("%s: name %q, completeness %v", name, def.Name, def.Completeness)
		}
	}
}

func TestD041MorphCostsAreThePrintedOnes(t *testing.T) {
	for _, tc := range []struct{ name, oracle, faceUp string }{
		{"Dawning Purist", d041DawningPurist, "{1}{W}"},
		{"Disruptive Pitmage", d041DisruptivePitmage, "{U}"},
	} {
		ac := game.AlternativeCostByKey(tc.oracle, "morph")
		if ac == nil || ac.FaceDown == nil || ac.ManaCost != effects.MorphCastCost || ac.FaceDown.FaceUpCost != tc.faceUp {
			t.Errorf("%s: morph = %+v, want a {3} face-down cast turning up for %s", tc.name, ac, tc.faceUp)
		}
	}
}

func TestD041DauntingDefenderPreventsOneToYourClericsOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	defender := effectstest.B12Push(g, me.ID, "Daunting Defender", "Creature — Human Cleric", d041DauntingDefender, 3, 3)
	cleric := effectstest.B12Creature(g, me.ID, "My Cleric", "Creature — Human Cleric", 2, 9)
	bear := effectstest.B12Creature(g, me.ID, "My Bears", "Creature — Bear", 2, 9)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Cleric", "Creature — Human Cleric", 2, 9)
	src := effectstest.B12Creature(g, opp.ID, "Their Ogre", "Creature — Ogre", 3, 3)
	for _, tc := range []struct {
		name string
		id   uuid.UUID
		want int
	}{
		{"the Defender itself", defender, 2},
		{"my other Cleric", cleric, 2},
		{"my non-Cleric", bear, 3},
		{"their Cleric", theirs, 3},
	} {
		effectstest.P2Ping(t, g, src, tc.id, 3)
		effectstest.P1g2WantDamage(t, g, tc.id, tc.want, tc.name)
	}
	effectstest.P2Ping(t, g, src, cleric, 1)
	effectstest.P1g2WantDamage(t, g, cleric, 2, "a Cleric hit for 1 more (fully prevented)")
}

func TestD041DawningPuristMayDestroyAnEnchantmentOfTheVictim(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, victim := g.Seats[0], g.Seats[1]
	purist := effectstest.B12Push(g, me.ID, "Dawning Purist", "Creature — Human Cleric", d041DawningPurist, 2, 2)
	theirs := effectstest.B12Permanent(g, victim.ID, "Their Pact", "Enchantment")
	mine := effectstest.B12Permanent(g, me.ID, "My Pact", "Enchantment")
	other := effectstest.B12Permanent(g, g.Seats[2].ID, "Third Pact", "Enchantment")
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventDealDamage, Actor: me.ID, Source: purist, Target: victim.ID, Amount: 2, Combat: true})
	})
	effectstest.B04WaitForPick(t, g, me.ID)
	p := effectstest.LatestPickTarget(g, me.ID)
	if !effectstest.HasID(p.PickTargetCards, theirs) || effectstest.HasID(p.PickTargetCards, mine) || effectstest.HasID(p.PickTargetCards, other) {
		t.Fatalf("offered %v, want only the victim's enchantment", p.PickTargetCards)
	}
	effectstest.PickCard(t, g, me.ID, theirs)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(theirs) {
		t.Error("the enchantment survived")
	}
	if !g.Battlefield.Contains(mine) || !g.Battlefield.Contains(other) {
		t.Error("an enchantment the victim doesn't control was destroyed")
	}
}

// The entering creature's controller picks the target and answers the
// "may", though Death Match's controller controls the ability.
func TestD041DeathMatchLetsTheEnteringCreaturesControllerShrinkACreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushPermanentForTest(g, me.ID, "Death Match", d041DeathMatch, "Enchantment")
	victim := effectstest.B12Creature(g, me.ID, "My Ogre", "Creature — Ogre", 4, 4)
	id := uuid.New()
	effectstest.PlayerByIDForTest(g, opp.ID).Hand.PushTop(game.Card{
		InstanceID: id, Name: "Their Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: opp.ID, Controller: opp.ID,
	})
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: opp.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, id); err != nil {
		t.Fatalf("enter: %v", err)
	}
	effectstest.B04WaitForPick(t, g, opp.ID)
	effectstest.PickCard(t, g, opp.ID, victim)
	effectstest.AnswerLatestTriggerPrompt(t, g, opp.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if p, th := effectstest.MkmMPPT(t, g, victim); p != 1 || th != 1 {
		t.Errorf("the Ogre is %d/%d, want 1/1", p, th)
	}
}

func TestD041DeathMatchDeclinedDoesNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushPermanentForTest(g, me.ID, "Death Match", d041DeathMatch, "Enchantment")
	victim := effectstest.B12Creature(g, me.ID, "My Ogre", "Creature — Ogre", 4, 4)
	id := uuid.New()
	effectstest.PlayerByIDForTest(g, me.ID).Hand.PushTop(game.Card{
		InstanceID: id, Name: "My Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID,
	})
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, id); err != nil {
		t.Fatalf("enter: %v", err)
	}
	effectstest.B04WaitForPick(t, g, me.ID)
	effectstest.PickCard(t, g, me.ID, victim)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if p, th := effectstest.MkmMPPT(t, g, victim); p != 4 || th != 4 {
		t.Errorf("the Ogre is %d/%d, want 4/4", p, th)
	}
}

func TestD041DeathPulseShrinksByFour(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	ogre := effectstest.B12Creature(g, opp.ID, "Their Ogre", "Creature — Ogre", 5, 5)
	effectstest.CastCatalogSpell(t, g, "Death Pulse", "Instant", d041DeathPulse, effectstest.CardTarget(ogre))
	effectstest.PassPriorityAroundTable(t, g)
	if p, th := effectstest.MkmMPPT(t, g, ogre); p != 1 || th != 1 {
		t.Errorf("the Ogre is %d/%d, want 1/1", p, th)
	}
}

func TestD041DeathPulseCyclingShrinksByOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	ogre := effectstest.B12Creature(g, opp.ID, "Their Ogre", "Creature — Ogre", 5, 5)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.CycleFromHand(t, g, "Death Pulse", "Instant", d041DeathPulse, "{B}{B}{B}{B}")
	effectstest.B04WaitForPick(t, g, me.ID)
	effectstest.PickCard(t, g, me.ID, ogre)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if p, th := effectstest.MkmMPPT(t, g, ogre); p != 4 || th != 4 {
		t.Errorf("the Ogre is %d/%d, want 4/4", p, th)
	}
}

func TestD041DefensiveManeuversBoostsEveryCreatureOfTheChosenType(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := effectstest.B12Creature(g, me.ID, "My Cleric", "Creature — Human Cleric", 1, 1)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Cleric", "Creature — Human Cleric", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "My Bears", "Creature — Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Defensive Maneuvers", "Instant", d041DefensiveManeuvers, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerCreatureType(t, g, me.ID, "Cleric")
	for name, tc := range map[string]struct {
		id         uuid.UUID
		power, tou int
	}{"my Cleric": {mine, 1, 5}, "their Cleric": {theirs, 1, 5}, "my Bear": {bear, 2, 2}} {
		if p, th := effectstest.MkmMPPT(t, g, tc.id); p != tc.power || th != tc.tou {
			t.Errorf("%s is %d/%d, want %d/%d", name, p, th, tc.power, tc.tou)
		}
	}
}

func TestD041DiscipleOfMaliceHasProtectionAndCycles(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	id := effectstest.B12Push(g, me.ID, "Disciple of Malice", "Creature — Human Cleric", d041DiscipleOfMalice, 1, 2)
	if !effectstest.EffectiveAbilitiesContain(t, g, id, "protection from white") {
		t.Error("no protection from white")
	}
	effectstest.Ons1Cycle(t, g, "Disciple of Malice", "Creature — Human Cleric", d041DiscipleOfMalice, "{C}{C}")
}

func TestD041DispersingOrbSacrificesAPermanentToBounceAnother(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	orb := effectstest.B12Push(g, me.ID, "Dispersing Orb", "Enchantment", d041DispersingOrb, 0, 0)
	fodder := effectstest.B12Permanent(g, me.ID, "My Rock", "Artifact")
	theirs := effectstest.B12Permanent(g, opp.ID, "Their Rock", "Artifact")
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{C}{C}{C}{U}"); err != nil {
		t.Fatal(err)
	}
	if err := g.ActivateCatalogAbility(me.ID, orb, 0, game.ActivateAbilityParams{
		SacrificeIDs: []uuid.UUID{fodder}, Targets: effectstest.CardTarget(theirs), Strict: true,
	}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(fodder) || g.Battlefield.Contains(theirs) {
		t.Error("the sacrifice or the bounce did not happen")
	}
	if !effectstest.PlayerByIDForTest(g, opp.ID).Hand.Contains(theirs) {
		t.Error("the target did not return to its owner's hand")
	}
}

func TestD041DisruptivePitmageCountersUnlessThePlayerPaysOne(t *testing.T) {
	for _, pays := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
		mage := effectstest.B12Push(g, me.ID, "Disruptive Pitmage", "Creature — Human Wizard", d041DisruptivePitmage, 1, 1)
		g.WithWriteLock(func() {
			for i := range g.Battlefield.Cards {
				if g.Battlefield.Cards[i].InstanceID == mage {
					g.Battlefield.Cards[i].SummonedThisTurn = false
				}
			}
		})
		spell := uuid.New()
		opp.Hand.PushTop(game.Card{InstanceID: spell, Name: "Lightning Bolt", TypeLine: "Instant", OracleID: effectstest.LightningBoltOracle,
			ManaCost: "{R}", Owner: opp.ID, Controller: opp.ID})
		effectstest.AddPool(t, g, opp.ID, "{R}")
		if err := g.CastSpell(opp.ID, spell, game.CastSpellParams{Strict: true, Targets: effectstest.PlayerRefs(me.ID)}); err != nil {
			t.Fatalf("cast: %v", err)
		}
		life := me.Life
		effectstest.RavB2MustActivate(t, g, me.ID, mage, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(spell)})
		effectstest.PassPriorityAroundTable(t, g)
		if !effectstest.HasPayUnlessFor(g, opp.ID) {
			t.Fatal("the spell's controller was not asked to pay {1}")
		}
		if pays {
			effectstest.B06AddMana(opp, "C")
		}
		effectstest.AnswerPayUnless(t, g, opp.ID, pays)
		effectstest.PassPriorityAroundTable(t, g)
		if resolved := me.Life == life-3; resolved != pays {
			t.Errorf("paid %v: the Bolt resolved = %v (life %d -> %d)", pays, resolved, life, me.Life)
		}
	}
}

func TestD041DiveBomberSacrificesToHitAnAttackerOrBlocker(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := effectstest.SeatsForCombat(g)
	bomber := effectstest.B12Push(g, me.ID, "Dive Bomber", "Creature — Bird Soldier", d041DiveBomber, 2, 2)
	idle := effectstest.B12Creature(g, them.ID, "Idle Bear", "Creature — Bear", 2, 5)
	attacker := effectstest.B12Creature(g, them.ID, "Attacking Bear", "Creature — Bear", 2, 5)
	effectstest.AttackIntoBlocks(t, g, me.ID, attacker)
	if err := g.ActivateCatalogAbility(me.ID, bomber, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(idle), Strict: true}); err == nil {
		t.Fatal("the Bomber targeted a creature that is neither attacking nor blocking")
	}
	if err := g.ActivateCatalogAbility(me.ID, bomber, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(attacker), Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if g.Battlefield.Contains(bomber) {
		t.Error("the Bomber was not sacrificed to pay")
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.P1g2WantDamage(t, g, attacker, 2, "the attacker")
}

func TestD041DoomCannonSacrificesACreatureOfTheChosenTypeForThree(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	cannon := effectstest.B12Push(g, me.ID, "Doom Cannon", "Artifact", d041DoomCannon, 0, 0)
	g.WithWriteLock(func() { g.SetNamedTribeForEffect(cannon, "Goblin") })
	goblin := effectstest.B12Creature(g, me.ID, "My Goblin", "Creature — Goblin", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "My Bears", "Creature — Bear", 2, 2)
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{C}{C}{C}"); err != nil {
		t.Fatal(err)
	}
	if err := g.ActivateCatalogAbility(me.ID, cannon, 0, game.ActivateAbilityParams{
		SacrificeIDs: []uuid.UUID{bear}, Targets: effectstest.PlayerRefs(opp.ID), Strict: true,
	}); err == nil {
		t.Fatal("a Bear paid for a Goblin cost")
	}
	life := opp.Life
	if err := g.ActivateCatalogAbility(me.ID, cannon, 0, game.ActivateAbilityParams{
		SacrificeIDs: []uuid.UUID{goblin}, Targets: effectstest.PlayerRefs(opp.ID), Strict: true,
	}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(goblin) || opp.Life != life-3 {
		t.Errorf("goblin on battlefield %v, life %d -> %d, want the Goblin gone and 3 damage", g.Battlefield.Contains(goblin), life, opp.Life)
	}
}
