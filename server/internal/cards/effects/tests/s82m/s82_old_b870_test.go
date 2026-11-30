package testss82m

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b870_test.go — S82 OLD batch 870 (Legends: Auras, #5639), each Aura
// cast and attached through the real spell path.

const (
	oldb870DreamCoat   = "988aaf54-2e46-4afc-ae37-b0a01191a1f1"
	oldb870Brute       = "99587b7a-cbd0-4ade-b517-50aaf0635fb1"
	oldb870Cocoon      = "9e35d450-00af-4f40-a4ee-bc7844ff5628"
	oldb870Authority   = "b4faba1a-23db-4678-9ce6-a7816105f22a"
	oldb870Seeker      = "ca00eb17-e5c3-42c8-a665-431f5f95b67f"
	oldb870Warrior     = "dab28bc6-3b2a-444f-b596-0a8d95d6d28c"
	oldb870Shackle     = "ddb770c1-a783-49c9-a36d-2434b8580743"
	oldb870Backfire    = "e04fa58e-be7a-4c9c-98d0-48241742a41b"
	oldb870Cloak       = "fadfa9f9-d096-4083-8630-1c18928133ff"
	oldb870ShockOracle = "a9d288b8-cdc1-4e55-a0c9-d6edfc95e65d"
	oldb870MurderOracl = "938b4e2c-88d9-4637-bc00-e228920c9a78"
)

func TestOldB870EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldb870DreamCoat: "Dream Coat", oldb870Brute: "The Brute", oldb870Cocoon: "Cocoon",
		oldb870Authority: "Infinite Authority", oldb870Seeker: "Seeker", oldb870Warrior: "Eternal Warrior",
		oldb870Shackle: "Spirit Shackle", oldb870Backfire: "Backfire", oldb870Cloak: "Spectral Cloak",
	} {
		effectstest.CmdrB21AssertFull(t, oracle, name)
	}
}

func oldb870Size(t *testing.T, g *game.Game, id uuid.UUID, p, tough int) {
	t.Helper()
	if gp, gt := effectstest.PtOf(t, g, id); gp != p || gt != tough {
		t.Errorf("creature is %d/%d, want %d/%d", gp, gt, p, tough)
	}
}

func oldb870Counter(g *game.Game, id uuid.UUID, kind string) int {
	n := 0
	g.ReadSnapshot(func() {
		if c := effectstest.FindBattlefieldCardForTest(g, id); c != nil {
			n = c.Counters[kind]
		}
	})
	return n
}

func TestOldB870DreamCoatRecolorsOnceEachTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	aura := effectstest.Enchant(t, g, "Dream Coat", oldb870DreamCoat, bear)
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, aura, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activating Dream Coat: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.PendingOfKind(g, game.PendingChoiceColor); c == nil || !c.ColorMulti {
		t.Fatalf("prompt %+v, want a multi color pick", c)
	}
	effectstest.AnswerColor(t, g, me.ID, "WB")
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.EffectiveColors(t, g, bear); len(got) != 2 || !slices.Contains(got, "W") || !slices.Contains(got, "B") {
		t.Errorf("colors %v, want white and black", got)
	}
	if err := g.ActivateCatalogAbility(me.ID, aura, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("Dream Coat activated twice in one turn")
	}
	effectstest.RunCleanup(t, g)
	if got := effectstest.EffectiveColors(t, g, bear); len(got) != 2 {
		t.Errorf("after the turn colors %v: the change should last", got)
	}
}

func TestOldB870TheBrutePumpsAndRegenerates(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	aura := effectstest.Enchant(t, g, "The Brute", oldb870Brute, bear)
	oldb870Size(t, g, bear, 3, 2)
	effectstest.AdvanceToMain(t, g)
	effectstest.PayMana(t, g, me, "{R}{R}{R}")
	if err := g.ActivateCatalogAbility(me.ID, aura, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("regenerate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.CastCatalogSpell(t, g, "Murder", "Instant", oldb870MurderOracl, []game.TargetRef{{Kind: game.TargetCard, ID: bear}})
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(bear) {
		t.Fatal("the regeneration shield did not save the creature")
	}
	if !effectstest.IsTapped(g, bear) {
		t.Error("a regenerated creature is tapped")
	}
}

func TestOldB870CocoonHoldsTheCreatureDownThenHatches(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	aura := effectstest.Enchant(t, g, "Cocoon", oldb870Cocoon, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.IsTapped(g, bear) {
		t.Fatal("Cocoon did not tap the creature")
	}
	if got := oldb870Counter(g, aura, "pupa"); got != 3 {
		t.Fatalf("pupa counters %d, want 3", got)
	}
	for i, want := range []int{2, 1, 0} {
		effectstest.AdvanceToUpkeepOf(t, g, 1)
		effectstest.AdvanceToUpkeepOf(t, g, 0)
		if !effectstest.IsTapped(g, bear) {
			t.Fatalf("upkeep %d: the creature untapped with a pupa counter on the Aura", i+1)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if got := oldb870Counter(g, aura, "pupa"); got != want {
			t.Fatalf("upkeep %d: pupa counters %d, want %d", i+1, got, want)
		}
	}
	// The fourth upkeep: no counter to remove. The creature untapped in the
	// untap step (no counters were left on the Aura), then the Aura goes.
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	if effectstest.IsTapped(g, bear) {
		t.Error("the creature stayed tapped with no pupa counters")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(aura) {
		t.Error("Cocoon was not sacrificed")
	}
	if got := oldb870Counter(g, bear, game.CounterPlusOne); got != 1 {
		t.Errorf("+1/+1 counters %d, want 1", got)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, bear, "flying") {
		t.Error("the creature did not gain flying")
	}
}

func TestOldB870CocoonOnlyEnchantsYourOwnCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	theirs := effectstest.B12Creature(g, g.Seats[1].ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	if err := effectstest.CastCatalogSpellErr(t, g, "Cocoon", "Enchantment — Aura", oldb870Cocoon,
		[]game.TargetRef{{Kind: game.TargetCard, ID: theirs}}); err == nil {
		t.Error("Cocoon enchanted a creature its caster doesn't control")
	}
}

func oldb870Combat(t *testing.T, g *game.Game, attacker, blocker uuid.UUID, defender *game.Player) {
	t.Helper()
	effectstest.DeclareAttack(t, g, defender.ID, attacker)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(blocker, attacker); err != nil {
		t.Fatalf("DeclareBlocker: %v", err)
	}
	if err := g.FinishBlocks(defender.ID); err != nil {
		t.Fatal(err)
	}
}

func TestOldB870InfiniteAuthorityDestroysASmallBlockerAndGrows(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	host := effectstest.B12Creature(g, me.ID, "Host", "Creature — Ogre", 1, 5)
	effectstest.Enchant(t, g, "Infinite Authority", oldb870Authority, host)
	wall := effectstest.B12Creature(g, opp.ID, "Wall", "Creature — Wall", 0, 3)
	oldb870Combat(t, g, host, wall, opp)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(wall) {
		t.Fatal("the blocker was destroyed before the end of combat")
	}
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(wall) {
		t.Fatal("the blocker was not destroyed at end of combat")
	}
	if got := oldb870Counter(g, host, game.CounterPlusOne); got != 0 {
		t.Fatalf("the counter came before the end step: %d", got)
	}
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if got := oldb870Counter(g, host, game.CounterPlusOne); got != 1 {
		t.Errorf("+1/+1 counters %d, want 1", got)
	}
}

func TestOldB870InfiniteAuthorityWhenEnchantedCreatureBlocks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	host := effectstest.B12Creature(g, opp.ID, "Host", "Creature — Ogre", 1, 5)
	effectstest.Enchant(t, g, "Infinite Authority", oldb870Authority, host)
	attacker := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 1, 3)
	oldb870Combat(t, g, attacker, host, opp)
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(attacker) {
		t.Error("the creature blocked by the enchanted one survived")
	}
}

func TestOldB870InfiniteAuthorityIgnoresToughnessFourAndMore(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	host := effectstest.B12Creature(g, me.ID, "Host", "Creature — Ogre", 1, 6)
	effectstest.Enchant(t, g, "Infinite Authority", oldb870Authority, host)
	wall := effectstest.B12Creature(g, opp.ID, "Wall", "Creature — Wall", 0, 4)
	oldb870Combat(t, g, host, wall, opp)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(wall) {
		t.Error("a toughness 4 blocker was destroyed")
	}
}

func TestOldB870SeekerLimitsBlockers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	host := effectstest.B12Creature(g, me.ID, "Host", "Creature — Ogre", 2, 2)
	effectstest.Enchant(t, g, "Seeker", oldb870Seeker, host)
	green := effectstest.B12Creature(g, opp.ID, "Green", "Creature — Bear", 2, 2)
	white := effectstest.B12Creature(g, opp.ID, "White", "Creature — Knight", 2, 2)
	artifact := effectstest.B12Creature(g, opp.ID, "Golem", "Artifact Creature — Golem", 2, 2)
	g.WithWriteLock(func() {
		effectstest.FindBattlefieldCardForTest(g, white).Colors = []string{"W"}
		effectstest.FindBattlefieldCardForTest(g, green).Colors = []string{"G"}
	})
	effectstest.DeclareAttack(t, g, opp.ID, host)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(green, host); err == nil {
		t.Error("a green non-artifact creature blocked the enchanted creature")
	}
	if err := g.DeclareBlocker(white, host); err != nil {
		t.Errorf("a white creature could not block: %v", err)
	}
	if err := g.DeclareBlocker(artifact, host); err != nil {
		t.Errorf("an artifact creature could not block: %v", err)
	}
}

func TestOldB870EternalWarriorGivesVigilance(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	host := effectstest.B12Creature(g, me.ID, "Host", "Creature — Ogre", 2, 2)
	effectstest.Enchant(t, g, "Eternal Warrior", oldb870Warrior, host)
	if !effectstest.HasKeywordOnBattlefield(t, g, host, "vigilance") {
		t.Fatal("the enchanted creature has no vigilance")
	}
	effectstest.DeclareAttack(t, g, opp.ID, host)
	if effectstest.IsTapped(g, host) {
		t.Error("a vigilant attacker tapped")
	}
}

func TestOldB870SpiritShacklePutsAMinusCounterWhenItTaps(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	host := effectstest.B12Creature(g, me.ID, "Host", "Creature — Ogre", 2, 4)
	effectstest.Enchant(t, g, "Spirit Shackle", oldb870Shackle, host)
	effectstest.DeclareAttack(t, g, opp.ID, host)
	effectstest.PassPriorityAroundTable(t, g)
	if got := oldb870Counter(g, host, "-0/-2"); got != 1 {
		t.Fatalf("-0/-2 counters %d, want 1", got)
	}
	oldb870Size(t, g, host, 2, 2)
}

func TestOldB870BackfireReflectsDamageDealtToYou(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	host := effectstest.B12Creature(g, opp.ID, "Host", "Creature — Ogre", 3, 3)
	effectstest.Enchant(t, g, "Backfire", oldb870Backfire, host)
	effectstest.AdvanceToNextSeatsTurn(t, g)
	myLife, theirLife := me.Life, opp.Life
	effectstest.DeclareAttack(t, g, me.ID, host)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != myLife-3 {
		t.Fatalf("the Aura's controller's life %d, want %d", me.Life, myLife-3)
	}
	if opp.Life != theirLife-3 {
		t.Errorf("the creature's controller's life %d, want %d", opp.Life, theirLife-3)
	}
}

func TestOldB870BackfireIgnoresDamageToOthers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	host := effectstest.B12Creature(g, me.ID, "Host", "Creature — Ogre", 3, 3)
	effectstest.Enchant(t, g, "Backfire", oldb870Backfire, host)
	myLife := me.Life
	effectstest.DeclareAttack(t, g, opp.ID, host)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != myLife {
		t.Errorf("life %d, want %d: damage to another player is not reflected", me.Life, myLife)
	}
}

func TestOldB870SpectralCloakHasShroudOnlyWhileUntapped(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	host := effectstest.B12Creature(g, opp.ID, "Host", "Creature — Ogre", 2, 2)
	effectstest.Enchant(t, g, "Spectral Cloak", oldb870Cloak, host)
	effectstest.AdvanceToMain(t, g)
	target := []game.TargetRef{{Kind: game.TargetCard, ID: host}}
	if err := effectstest.CastCatalogSpellErr(t, g, "Shock", "Instant", oldb870ShockOracle, target); err == nil {
		t.Fatal("an untapped enchanted creature was targeted")
	}
	g.WithWriteLock(func() {
		effectstest.FindBattlefieldCardForTest(g, host).Tapped = true
		g.BumpLayerVersionForTest()
	})
	if err := effectstest.CastCatalogSpellErr(t, g, "Shock", "Instant", oldb870ShockOracle, target); err != nil {
		t.Errorf("a tapped enchanted creature was not targetable: %v", err)
	}
}
