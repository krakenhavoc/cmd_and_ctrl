package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b869_test.go — S82 OLD batch 869 (Legends: Auras, #5639), each Aura
// cast and attached through the real spell path.

const (
	oldb869Equinox     = "0fa2cb01-476e-4e82-94e6-9639e53a7743"
	oldb869Blight      = "19066c43-eccd-461b-9695-c3fad95dc1da"
	oldb869Torment     = "2172b724-9004-488e-88d3-a5fc48c50e41"
	oldb869Divine      = "292e7135-8804-43f2-a486-51ef97b83f77"
	oldb869Takkle      = "31d01633-86f8-4a3f-9c28-f6968e056ba3"
	oldb869RelicBind   = "35b9f327-d1f6-47d1-aefa-6f70f407b4bc"
	oldb869Puppet      = "42c7e933-f169-444b-917d-b4dca918d989"
	oldb869Venarian    = "5d7acb89-1778-409a-9e91-aaeadd13ca27"
	oldb869Imprison    = "632de66b-2314-4299-847c-16a84bf9121f"
	oldb869AntiMagic   = "6f78c1e2-e38f-431b-8864-8aad982e9912"
	oldb869ShockOracle = "a9d288b8-cdc1-4e55-a0c9-d6edfc95e65d"
	oldb869StoneRain   = "6e880df6-fc00-43d2-a9c8-f575f40b78c6"
)

func TestOldB869EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldb869Equinox: "Equinox", oldb869Blight: "Blight", oldb869Torment: "Demonic Torment",
		oldb869Divine: "Divine Transformation", oldb869Takkle: "Takklemaggot", oldb869RelicBind: "Relic Bind",
		oldb869Puppet: "Puppet Master", oldb869Venarian: "Venarian Gold", oldb869Imprison: "Imprison",
		oldb869AntiMagic: "Anti-Magic Aura",
	} {
		effectstest.CmdrB21AssertFull(t, oracle, name)
	}
}

func oldb869Counter(g *game.Game, id uuid.UUID, kind string) int {
	n := 0
	g.ReadSnapshot(func() {
		if c := effectstest.FindBattlefieldCardForTest(g, id); c != nil {
			n = c.Counters[kind]
		}
	})
	return n
}

func TestOldB869DivineTransformationGivesPlusThreePlusThree(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	bear := effectstest.B12Creature(g, g.Seats[0].ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.Enchant(t, g, "Divine Transformation", oldb869Divine, bear)
	oldb774Size(t, g, bear, 5, 5)
}

func TestOldB869AntiMagicAuraBarsSpellsButNotAbilitiesAndOtherAuras(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	bear := effectstest.B12Creature(g, g.Seats[1].ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	effectstest.Enchant(t, g, "Anti-Magic Aura", oldb869AntiMagic, bear)
	target := []game.TargetRef{{Kind: game.TargetCard, ID: bear}}
	if err := effectstest.CastCatalogSpellErr(t, g, "Shock", "Instant", oldb869ShockOracle, target); err == nil {
		t.Error("a spell targeted the enchanted creature")
	}
	// Another Aura can't enchant it (CR 303.4d): the cast is refused.
	if err := effectstest.CastCatalogSpellErr(t, g, "Divine Transformation", "Enchantment — Aura", oldb869Divine, target); err == nil {
		t.Error("another Aura targeted the enchanted creature")
	}
}

func TestOldB869DemonicTormentCantAttackAndPreventsItsCombatDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 4)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Ogre", 3, 3)
	effectstest.Enchant(t, g, "Demonic Torment", oldb869Torment, mine)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(mine, opp.ID); err == nil {
		t.Fatal("the enchanted creature attacked")
	}
	_ = theirs
}

func TestOldB869DemonicTormentPreventsCombatDamageWhenBlocking(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	attacker := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Ogre", 3, 3)
	host := effectstest.B12Creature(g, opp.ID, "Host", "Creature — Bear", 2, 5)
	effectstest.Enchant(t, g, "Demonic Torment", oldb869Torment, host)
	effectstest.DeclareAttack(t, g, opp.ID, attacker)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(host, attacker); err != nil {
		t.Fatalf("the enchanted creature can't block: %v", err)
	}
	if err := g.FinishBlocks(opp.ID); err != nil {
		t.Fatal(err)
	}
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.DamageMarkedOn(g, attacker); got != 0 {
		t.Errorf("the attacker took %d combat damage from the enchanted blocker", got)
	}
	if got := effectstest.DamageMarkedOn(g, host); got != 3 {
		t.Errorf("the enchanted blocker took %d, want 3", got)
	}
}

func TestOldB869BlightDestroysTheLandWhenItBecomesTapped(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	land := effectstest.FreeSpellPermanent(g, me.ID, "Forest", "Basic Land — Forest")
	other := effectstest.FreeSpellPermanent(g, me.ID, "Island", "Basic Land — Island")
	effectstest.AdvanceToMain(t, g)
	effectstest.Enchant(t, g, "Blight", oldb869Blight, land)
	effectstest.TapForMana(t, g, me.ID, other)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(land) {
		t.Fatal("tapping another land destroyed the enchanted one")
	}
	effectstest.TapForMana(t, g, me.ID, land)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(land) {
		t.Error("the enchanted land survived becoming tapped")
	}
}

func TestOldB869TakklemaggotPutsAMinusCounterInItsControllersUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 3)
	aura := effectstest.Enchant(t, g, "Takklemaggot", oldb869Takkle, bear)
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	if effectstest.TriggerOnStack(g, aura) == nil {
		t.Fatal("Takklemaggot's upkeep trigger is not on the stack in the creature's controller's upkeep")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := oldb869Counter(g, bear, "-0/-1"); got != 1 {
		t.Fatalf("the creature has %d -0/-1 counters, want 1", got)
	}
	oldb774Size(t, g, bear, 2, 2)
}

func TestOldB869TakklemaggotReturnsAsAnEnchantmentWhenTheCreatureDies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	aura := effectstest.Enchant(t, g, "Takklemaggot", oldb869Takkle, bear)
	effectstest.KillCreature(t, g, opp.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(aura) {
		t.Fatal("Takklemaggot did not return to the battlefield")
	}
	var controller uuid.UUID
	var isAura bool
	g.ReadSnapshot(func() {
		c := effectstest.FindBattlefieldCardForTest(g, aura)
		controller, isAura = c.Controller, c.IsAura()
	})
	if controller != me.ID || isAura {
		t.Errorf("it returned under %v as an Aura=%v, want you, as a non-Aura enchantment", controller, isAura)
	}
}

func TestOldB869VenarianGoldTapsAndPutsXSleepCountersThenWakes(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.Pr8CastX(t, g, "Venarian Gold", "Enchantment — Aura", oldb869Venarian, 2,
		[]game.TargetRef{{Kind: game.TargetCard, ID: bear}})
	if !effectstest.IsTapped(g, bear) {
		t.Fatal("the enchanted creature is untapped")
	}
	if got := oldb869Counter(g, bear, "sleep"); got != 2 {
		t.Fatalf("sleep counters: %d, want 2", got)
	}
	// Its controller's next untap step: it stays tapped, and the upkeep
	// removes a counter.
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.IsTapped(g, bear) {
		t.Error("it untapped with a sleep counter on it")
	}
	if got := oldb869Counter(g, bear, "sleep"); got != 1 {
		t.Errorf("sleep counters after one upkeep: %d, want 1", got)
	}
}

func TestOldB869VenarianGoldWithNoSleepCounterUntaps(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.Pr8CastX(t, g, "Venarian Gold", "Enchantment — Aura", oldb869Venarian, 0,
		[]game.TargetRef{{Kind: game.TargetCard, ID: bear}})
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.IsTapped(g, bear) {
		t.Error("with X = 0 the creature stayed tapped")
	}
}

func TestOldB869PuppetMasterReturnsTheCreatureAndMayPayToReturnItself(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	aura := effectstest.Enchant(t, g, "Puppet Master", oldb869Puppet, bear)
	effectstest.KillCreature(t, g, opp.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	inHand := func(p *game.Player, id uuid.UUID) bool {
		for _, c := range p.Hand.Cards {
			if c.InstanceID == id {
				return true
			}
		}
		return false
	}
	if !inHand(opp, bear) {
		t.Fatal("the creature did not return to its owner's hand")
	}
	effectstest.PayMana(t, g, me, "{U}{U}{U}")
	effectstest.AnswerPayUnless(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if !inHand(me, aura) {
		t.Error("paying {U}{U}{U} did not return the Aura to its owner's hand")
	}
}

func TestOldB869PuppetMasterDeclinedLeavesTheAuraInTheGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	aura := effectstest.Enchant(t, g, "Puppet Master", oldb869Puppet, bear)
	effectstest.KillCreature(t, g, opp.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPayUnless(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	for _, c := range me.Hand.Cards {
		if c.InstanceID == aura {
			t.Fatal("declining returned the Aura")
		}
	}
}

const oldb869TapperOracle = "test-s82-old-b869-tapper"

func oldb869RegisterTapper(t *testing.T) {
	t.Helper()
	gain := func(g *game.Game, item *game.StackItem) error {
		return effects.GainLife{Player: item.Controller, Amount: 1}.Apply(effects.NewContext(g, item))
	}
	effectstest.RegisterForTest(t, effects.Spec{
		OracleID: oldb869TapperOracle,
		Name:     "Tapper",
		Activated: []effects.ActivatedAbility{
			{Label: "{T}: You gain 1 life.", Cost: effects.TapCost(), Effect: gain},
			{Label: "{1}: You gain 1 life.", Cost: effects.ManaCost("{1}"), Effect: gain},
		},
	})
}

const oldb869NoopTapperOracle = "test-s82-old-b869-noop-tapper"

// oldb869RegisterNoopTapper registers an artifact whose {T} ability does nothing,
// a way to tap it that moves no life total.
func oldb869RegisterNoopTapper(t *testing.T) {
	t.Helper()
	effectstest.RegisterForTest(t, effects.Spec{
		OracleID: oldb869NoopTapperOracle,
		Name:     "Noop Tapper",
		Activated: []effects.ActivatedAbility{
			{Label: "{T}: Nothing happens.", Cost: effects.TapCost(), Effect: func(*game.Game, *game.StackItem) error { return nil }},
		},
	})
}

func oldb869PayOne(t *testing.T, g *game.Game, p *game.Player, pay bool) {
	t.Helper()
	if pay {
		effectstest.PayMana(t, g, p, "{R}")
	}
	effectstest.AnswerPayUnless(t, g, p.ID, pay)
	effectstest.PassPriorityAroundTable(t, g)
}

func TestOldB869ImprisonPayingCountersATapAbility(t *testing.T) {
	oldb869RegisterTapper(t)
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	host := effectstest.PushCatalogPermanent(g, opp.ID, "Tapper", "Creature — Bear", oldb869TapperOracle, false)
	aura := effectstest.Enchant(t, g, "Imprison", oldb869Imprison, host)
	effectstest.AdvanceToMain(t, g)
	life := opp.Life
	if err := g.ActivateCatalogAbility(opp.ID, host, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activating the tap ability: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	oldb869PayOne(t, g, me, true)
	if opp.Life != life {
		t.Errorf("the countered ability resolved: life %d, want %d", opp.Life, life)
	}
	if !g.Battlefield.Contains(aura) {
		t.Error("Imprison was destroyed though its controller paid")
	}
}

func TestOldB869ImprisonDecliningDestroysTheAuraAndTheAbilityResolves(t *testing.T) {
	oldb869RegisterTapper(t)
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	host := effectstest.PushCatalogPermanent(g, opp.ID, "Tapper", "Creature — Bear", oldb869TapperOracle, false)
	aura := effectstest.Enchant(t, g, "Imprison", oldb869Imprison, host)
	effectstest.AdvanceToMain(t, g)
	life := opp.Life
	if err := g.ActivateCatalogAbility(opp.ID, host, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activating the tap ability: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	oldb869PayOne(t, g, me, false)
	if g.Battlefield.Contains(aura) {
		t.Error("declining did not destroy Imprison")
	}
	if opp.Life != life+1 {
		t.Errorf("the ability did not resolve: life %d, want %d", opp.Life, life+1)
	}
}

func TestOldB869ImprisonIgnoresAnAbilityWithNoTapSymbol(t *testing.T) {
	oldb869RegisterTapper(t)
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	host := effectstest.PushCatalogPermanent(g, opp.ID, "Tapper", "Creature — Bear", oldb869TapperOracle, false)
	effectstest.Enchant(t, g, "Imprison", oldb869Imprison, host)
	effectstest.AdvanceToMain(t, g)
	effectstest.PayMana(t, g, opp, "{R}")
	if err := g.ActivateCatalogAbility(opp.ID, host, 1, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activating the mana-cost ability: %v", err)
	}
	if effectstest.HasPayUnlessFor(g, g.Seats[0].ID) {
		t.Error("Imprison asked about an ability with no {T} in its cost")
	}
}

func TestOldB869ImprisonAttackPayingTapsAndRemovesFromCombat(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	host := effectstest.B12Creature(g, opp.ID, "Host", "Creature — Ogre", 3, 3)
	effectstest.Enchant(t, g, "Imprison", oldb869Imprison, host)
	// Imprison's controller is seat 0; the creature attacks on seat 1's turn.
	effectstest.AdvanceToNextSeatsTurn(t, g)
	effectstest.DeclareAttack(t, g, me.ID, host)
	effectstest.PassPriorityAroundTable(t, g)
	oldb869PayOne(t, g, me, true)
	if !effectstest.IsTapped(g, host) {
		t.Error("the creature was not tapped")
	}
	g.ReadSnapshot(func() {
		if c := effectstest.FindBattlefieldCardForTest(g, host); c == nil || c.AttackingTarget != uuid.Nil {
			t.Error("the creature is still attacking")
		}
	})
}

func TestOldB869ImprisonAttackDecliningDestroysTheAura(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	host := effectstest.B12Creature(g, opp.ID, "Host", "Creature — Ogre", 3, 3)
	aura := effectstest.Enchant(t, g, "Imprison", oldb869Imprison, host)
	effectstest.AdvanceToNextSeatsTurn(t, g)
	effectstest.DeclareAttack(t, g, me.ID, host)
	effectstest.PassPriorityAroundTable(t, g)
	oldb869PayOne(t, g, me, false)
	if g.Battlefield.Contains(aura) {
		t.Error("declining did not destroy Imprison")
	}
}

func TestOldB869ImprisonBlockPayingUnblocksTheAttacker(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	attacker := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 2, 2)
	host := effectstest.B12Creature(g, opp.ID, "Host", "Creature — Ogre", 3, 3)
	effectstest.Enchant(t, g, "Imprison", oldb869Imprison, host)
	effectstest.DeclareAttack(t, g, opp.ID, attacker)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(host, attacker); err != nil {
		t.Fatal(err)
	}
	if err := g.FinishBlocks(opp.ID); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	life := opp.Life
	oldb869PayOne(t, g, me, true)
	if !effectstest.IsTapped(g, host) {
		t.Error("the blocker was not tapped")
	}
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-2 {
		t.Errorf("the attacker did not become unblocked: life %d, want %d", opp.Life, life-2)
	}
}

func TestOldB869EquinoxGrantsTheCounterAbilityToTheLand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	land := effectstest.FreeSpellPermanent(g, opp.ID, "Forest", "Basic Land — Forest")
	mine := effectstest.FreeSpellPermanent(g, me.ID, "Mountain", "Basic Land — Mountain")
	effectstest.ToMainForCost(t, g)
	effectstest.Enchant(t, g, "Equinox", oldb869Equinox, land)
	other := effectstest.FreeSpellPermanent(g, opp.ID, "Plains", "Basic Land — Plains")
	rain := effectstest.CastCatalogSpell(t, g, "Stone Rain", "Sorcery", oldb869StoneRain,
		[]game.TargetRef{{Kind: game.TargetCard, ID: other}})
	if err := g.PassPriority(); err != nil {
		t.Fatal(err)
	}
	if err := effectstest.ActivateOn(t, g, opp.ID, land, 0, rain); err != nil {
		t.Fatalf("the enchanted land's granted ability: %v", err)
	}
	for i := 0; i < 8 && g.Stack.Contains(rain); i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatal(err)
		}
	}
	if g.Stack.Contains(rain) || !g.Battlefield.Contains(other) {
		t.Error("Stone Rain at a land the enchanted land's controller controls was not countered")
	}
	_ = mine
}

// oldb869RelicBindTrigger taps the enchanted artifact, picks `modeIdx` for the
// trigger and the player `at` for its target, and lets it resolve.
func oldb869RelicBindTrigger(t *testing.T, modeIdx int, at func(me, opp *game.Player) uuid.UUID) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	oldb869RegisterNoopTapper(t)
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	artifact := effectstest.PushCatalogPermanent(g, opp.ID, "Noop Tapper", "Artifact", oldb869NoopTapperOracle, false)
	effectstest.AdvanceToMain(t, g)
	effectstest.Enchant(t, g, "Relic Bind", oldb869RelicBind, artifact)
	if err := g.ActivateCatalogAbility(opp.ID, artifact, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("tapping the artifact: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	mode := effectstest.ModePickChoiceFor(g, me.ID)
	if mode == nil {
		t.Fatal("no mode prompt for Relic Bind's trigger")
	}
	if err := g.ResolveModePick(mode.ID, me.ID, []int{modeIdx}); err != nil {
		t.Fatalf("ResolveModePick: %v", err)
	}
	var pick *game.PendingChoice
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoicePickTarget && c.Chooser == me.ID {
			pick = c
		}
	}
	if pick == nil {
		t.Fatal("no target prompt for the chosen mode")
	}
	if err := g.ResolvePickTarget(pick.ID, me.ID, game.TargetRef{Kind: game.TargetPlayer, ID: at(me, opp)}); err != nil {
		t.Fatalf("ResolvePickTarget: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	return g, me, opp
}

func TestOldB869RelicBindDamagesTargetPlayer(t *testing.T) {
	life := 0
	g, _, opp := oldb869RelicBindTrigger(t, 0, func(_, opp *game.Player) uuid.UUID { life = opp.Life; return opp.ID })
	_ = g
	if opp.Life != life-1 {
		t.Errorf("life %d, want %d", opp.Life, life-1)
	}
}

func TestOldB869RelicBindGainsTargetPlayerLife(t *testing.T) {
	life := 0
	_, me, _ := oldb869RelicBindTrigger(t, 1, func(me, _ *game.Player) uuid.UUID { life = me.Life; return me.ID })
	if me.Life != life+1 {
		t.Errorf("life %d, want %d", me.Life, life+1)
	}
}

func TestOldB869RelicBindCantEnchantYourOwnArtifact(t *testing.T) {
	oldb869RegisterNoopTapper(t)
	g := effectstest.NewCatalogGame(t)
	artifact := effectstest.PushCatalogPermanent(g, g.Seats[0].ID, "Noop Tapper", "Artifact", oldb869NoopTapperOracle, false)
	effectstest.AdvanceToMain(t, g)
	err := effectstest.CastCatalogSpellErr(t, g, "Relic Bind", "Enchantment — Aura", oldb869RelicBind,
		[]game.TargetRef{{Kind: game.TargetCard, ID: artifact}})
	if err == nil {
		t.Error("Relic Bind enchanted an artifact its caster controls")
	}
}
