package testso

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// ons_gap_d050_cards_test.go — Onslaught, GAP5 batch d050 (#5610, S82).

const (
	d050SandskinOracle      = "13628636-7fc1-426e-abac-07fc35caf81b"
	d050SearingFleshOracle  = "d9cb5ae8-5594-46c4-9b77-4f9c6402bcd2"
	d050SeasideHavenOracle  = "4adc39dd-8de1-4298-947c-ff666ec3adeb"
	d050BasiliskOracle      = "bf0f3d2a-6b6a-4822-888d-1d897a8b5aea"
	d050ShadesBreathOracle  = "6b4a4de7-ec26-45ab-a460-e6c005000bf0"
	d050BruiserOracle       = "b90e370a-5080-485e-a957-93d5f60e6cdb"
	d050SharedTriumphOracle = "64d022ab-5222-4a7a-ab8a-89749560f666"
	d050ShepherdOracle      = "af18e496-fef9-4869-867b-bdac653cafd0"
	d050SigilOracle         = "cb029c0f-b08a-4952-b236-8166b9f17119"
	d050SilentSpecterOracle = "49e70569-b0bc-4705-927e-eb1504925210"
)

func TestD050CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d050SandskinOracle:      "Sandskin",
		d050SearingFleshOracle:  "Searing Flesh",
		d050SeasideHavenOracle:  "Seaside Haven",
		d050BasiliskOracle:      "Serpentine Basilisk",
		d050ShadesBreathOracle:  "Shade's Breath",
		d050BruiserOracle:       "Shaleskin Bruiser",
		d050SharedTriumphOracle: "Shared Triumph",
		d050ShepherdOracle:      "Shepherd of Rot",
		d050SigilOracle:         "Sigil of the New Dawn",
		d050SilentSpecterOracle: "Silent Specter",
	} {
		def, ok := effects.Lookup(oracle)
		if !ok || def.Name != name || def.Completeness != effects.CompletenessFull || len(def.Caveats) != 0 {
			t.Errorf("%s: %+v, %v", name, def, ok)
		}
	}
}

func TestD050MorphCostsAreThePrintedOnes(t *testing.T) {
	for _, tc := range []struct{ name, oracle, faceUp string }{
		{"Serpentine Basilisk", d050BasiliskOracle, "{1}{G}{G}"},
		{"Silent Specter", d050SilentSpecterOracle, "{3}{B}{B}"},
	} {
		ac := game.AlternativeCostByKey(tc.oracle, "morph")
		if ac == nil || ac.FaceDown == nil || ac.ManaCost != effects.MorphCastCost || ac.FaceDown.FaceUpCost != tc.faceUp {
			t.Errorf("%s morph = %+v", tc.name, ac)
		}
	}
}

// d050Combat attacks `attacker` into the second seat, blocked by `blocker`
// (uuid.Nil for no block), through combat damage.
func d050Combat(t *testing.T, g *game.Game, attacker, blocker uuid.UUID) {
	t.Helper()
	opp := g.Seats[1]
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(attacker, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if blocker != uuid.Nil {
		if err := g.DeclareBlocker(blocker, attacker); err != nil {
			t.Fatalf("DeclareBlocker: %v", err)
		}
	}
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
}

func TestD050SandskinPreventsCombatDamageDealtToAndByTheEnchantedCreature(t *testing.T) {
	for _, enchantAttacker := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		attacker := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 5, 5)
		blocker := effectstest.B12Creature(g, opp.ID, "Blocker", "Creature — Bear", 5, 5)
		host := blocker
		if enchantAttacker {
			host = attacker
		}
		effectstest.CastCatalogSpell(t, g, "Sandskin", "Enchantment — Aura", d050SandskinOracle, effectstest.CardTarget(host))
		effectstest.PassPriorityAroundTable(t, g)
		d050Combat(t, g, attacker, blocker)
		if !g.Battlefield.Contains(attacker) || !g.Battlefield.Contains(blocker) {
			t.Errorf("enchantAttacker=%v: a 5/5 died though one of the pair is Sandskinned", enchantAttacker)
		}
	}
}

func TestD050SandskinLeavesNoncombatDamageAlone(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Sandskin", "Enchantment — Aura", d050SandskinOracle, effectstest.CardTarget(bear))
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.CastCatalogSpell(t, g, "Searing Flesh Stand-in", "Sorcery", effectstest.SlayingFireOracle, effectstest.CardTarget(bear))
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bear) {
		t.Error("noncombat damage was prevented")
	}
}

func TestD050SearingFleshDealsSevenToAnOpponentOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	if err := effectstest.CastCatalogSpellErrStrict(t, g, "Searing Flesh", "Sorcery", d050SearingFleshOracle,
		[]game.TargetRef{{Kind: game.TargetPlayer, ID: me.ID}}); err == nil {
		t.Fatal("Searing Flesh targeted its own caster")
	}
	before := opp.Life
	effectstest.CastCatalogSpell(t, g, "Searing Flesh", "Sorcery", d050SearingFleshOracle,
		[]game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != before-7 {
		t.Fatalf("life %d -> %d, want 7 less", before, opp.Life)
	}
}

func TestD050SeasideHavenTapsForColourlessAndSacrificesABirdToDraw(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.SeedLibrary(me, "A", "B", "C")
	haven := effectstest.B12Push(g, me.ID, "Seaside Haven", "Land", d050SeasideHavenOracle, 0, 0)
	bird := effectstest.B12Creature(g, me.ID, "Bird", "Creature — Bird", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{W}{U}"); err != nil {
		t.Fatal(err)
	}
	if err := g.ActivateCatalogAbility(me.ID, haven, 0, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{bear}}); err == nil {
		t.Fatal("sacrificed a Bear to Seaside Haven")
	}
	hand := len(me.Hand.Cards)
	if err := g.ActivateCatalogAbility(me.ID, haven, 0, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{bird}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bird) {
		t.Error("the Bird was not sacrificed")
	}
	if len(me.Hand.Cards) != hand+1 {
		t.Errorf("hand %d -> %d, want one more card", hand, len(me.Hand.Cards))
	}
	if c := effectstest.FindBattlefieldCardForTest(g, haven); c == nil || !c.Tapped {
		t.Error("the Haven stayed untapped")
	}
}

func TestD050SerpentineBasiliskDestroysWhatItDamagesAtEndOfCombat(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	basilisk := effectstest.B12Push(g, me.ID, "Serpentine Basilisk", "Creature — Basilisk", d050BasiliskOracle, 2, 3)
	blocker := effectstest.B12Creature(g, opp.ID, "Blocker", "Creature — Bear", 1, 6)
	d050Combat(t, g, basilisk, blocker)
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if g.Battlefield.Contains(blocker) {
		t.Error("the damaged creature survived end of combat")
	}
	if !g.Battlefield.Contains(basilisk) {
		t.Error("the Basilisk died to a 1-power blocker")
	}
}

func TestD050ShadesBreathMakesYourCreaturesBlackShadesWithAPump(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Shade's Breath", "Instant", d050ShadesBreathOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LayeredCard(t, g, mine)
	if e := c.Effective(); !c.HasSubtype("Shade") || c.HasSubtype("Bear") || len(e.Colors) != 1 || e.Colors[0] != "B" {
		t.Fatalf("mine is %v %v", e.Subtypes, e.Colors)
	}
	if o := effectstest.LayeredCard(t, g, theirs); o.HasSubtype("Shade") {
		t.Fatal("an opponent's creature became a Shade")
	}
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{B}"); err != nil {
		t.Fatal(err)
	}
	if err := g.ActivateCatalogAbility(me.ID, mine, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("pump: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.LayeredCard(t, g, mine); p.CurrentPower() != 3 || p.CurrentToughness() != 3 {
		t.Fatalf("after {B}: %d/%d, want 3/3", p.CurrentPower(), p.CurrentToughness())
	}
}

func TestD050ShaleskinBruiserGetsThreePerOtherAttackingBeast(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bruiser := effectstest.B12Push(g, me.ID, "Shaleskin Bruiser", "Creature — Beast", d050BruiserOracle, 4, 4)
	beast := effectstest.B12Creature(g, me.ID, "Beast", "Creature — Beast", 2, 2)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	for _, id := range []uuid.UUID{bruiser, beast, bear} {
		if err := g.DeclareAttacker(id, g.Seats[1].ID); err != nil {
			t.Fatalf("DeclareAttacker: %v", err)
		}
	}
	effectstest.LockInAttacks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.LayeredCard(t, g, bruiser); c.CurrentPower() != 7 {
		t.Fatalf("power %d, want 4 + 3 for the one other attacking Beast", c.CurrentPower())
	}
}

func TestD050SharedTriumphPumpsEveryCreatureOfTheChosenType(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	elf := effectstest.B12Creature(g, me.ID, "Elf", "Creature — Elf", 1, 1)
	theirElf := effectstest.B12Creature(g, opp.ID, "Their Elf", "Creature — Elf", 1, 1)
	ogre := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 1, 1)
	effectstest.PushNamedTribePermanent(t, g, me.ID, "Shared Triumph", "Enchantment", d050SharedTriumphOracle, "Elf")
	for id, want := range map[uuid.UUID]int{elf: 2, theirElf: 2, ogre: 1} {
		if c := effectstest.LayeredCard(t, g, id); c.CurrentPower() != want {
			t.Errorf("%s power %d, want %d", c.Name, c.CurrentPower(), want)
		}
	}
}

func TestD050ShepherdOfRotMakesEachPlayerLosePerZombie(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	shepherd := effectstest.B12Push(g, me.ID, "Shepherd of Rot", "Creature — Zombie Cleric", d050ShepherdOracle, 1, 1)
	effectstest.B12Creature(g, opp.ID, "Their Zombie", "Creature — Zombie", 2, 2)
	effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	lives := map[*game.Player]int{}
	for _, p := range g.Seats {
		lives[p] = p.Life
	}
	if err := g.ActivateCatalogAbility(me.ID, shepherd, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for p, before := range lives {
		if p.Life != before-2 {
			t.Errorf("%v: life %d -> %d, want 2 less (the Shepherd and their Zombie)", p.ID, before, p.Life)
		}
	}
}

func TestD050SigilOfTheNewDawnReturnsYourDyingCreatureForOnePlusW(t *testing.T) {
	for _, pay := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.B12Push(g, me.ID, "Sigil of the New Dawn", "Enchantment", d050SigilOracle, 0, 0)
		elk := effectstest.B12Creature(g, me.ID, "Elk", "Creature — Elk", 3, 3)
		theirs := effectstest.B12Creature(g, opp.ID, "Their Elk", "Creature — Elk", 3, 3)
		effectstest.B06AddMana(me, "C", "W")
		effectstest.KillCreature(t, g, opp.ID, theirs)
		effectstest.PassPriorityAroundTable(t, g)
		if effectstest.LatestChoiceOfKindFor(g, game.PendingChoicePayUnless, me.ID) != nil {
			t.Fatal("an opponent's creature dying asked for a payment")
		}
		effectstest.KillCreature(t, g, me.ID, elk)
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerPayUnless(t, g, me.ID, pay)
		effectstest.PassPriorityAroundTable(t, g)
		if got := me.Hand.Contains(elk); got != pay {
			t.Errorf("pay=%v: the Elk is in hand = %v", pay, got)
		}
	}
}

func TestD050SilentSpecterMakesThePlayerDiscardTwo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	specter := effectstest.B12Push(g, me.ID, "Silent Specter", "Creature — Specter", d050SilentSpecterOracle, 4, 4)
	if !effectstest.HasKeywordOnBattlefield(t, g, specter, "flying") {
		t.Error("no flying")
	}
	effectstest.D2dSetHand(opp, 5)
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventDealDamage, Actor: me.ID, Source: specter, Target: opp.ID, Amount: 4, Combat: true})
	})
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.DiscardOwed(g, opp.ID); n != 2 {
		t.Fatalf("the damaged player owes %d discards, want 2", n)
	}
	g2 := effectstest.NewCatalogGame(t)
	me2, opp2 := g2.Seats[0], g2.Seats[1]
	spec2 := effectstest.B12Push(g2, me2.ID, "Silent Specter", "Creature — Specter", d050SilentSpecterOracle, 4, 4)
	effectstest.D2dSetHand(opp2, 5)
	effectstest.DealNoncombatDamage(g2, me2.ID, spec2, opp2.ID)
	effectstest.PassPriorityAroundTable(t, g2)
	if n := effectstest.DiscardOwed(g2, opp2.ID); n != 0 {
		t.Errorf("noncombat damage asked for %d discards", n)
	}
}
