package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b872_test.go — S82 OLD batch 872 (Legends: pump and combat tricks,
// #5639), each card driven through the real cast and activation paths.

const (
	oldb872ShieldWall = "8148eaa4-6fde-41f2-9b87-ccfc4d8e822f"
	oldb872Beasts     = "9b0bc2d3-d64b-455a-a258-d3c91892f1a7"
	oldb872Sergeant   = "a6409aa6-035c-4859-8135-90d34d67f72c"
	oldb872Defender   = "c84496bc-6421-4930-a118-b0f9ee7e13f6"
	oldb872Wombat     = "c886eeb5-f86f-48c8-9adb-af13015972b1"
	oldb872Fortified  = "cef37acf-ee97-48bf-a605-b17efcce5ce8"
	oldb872Bats       = "da66f1db-0fde-4112-ae8e-0e63fc686835"
	oldb872Gabriel    = "e8521fdf-0896-4747-8c66-ea3bb69eb876"
	oldb872HellSwarm  = "f8df23ed-e239-435a-a4a9-cf10da6df28f"
)

func TestOldB872EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldb872ShieldWall: "Shield Wall", oldb872Beasts: "Beasts of Bogardan", oldb872Sergeant: "Kobold Drill Sergeant",
		oldb872Defender: "Great Defender", oldb872Wombat: "Rabid Wombat", oldb872Fortified: "Fortified Area",
		oldb872Bats: "Vampire Bats", oldb872Gabriel: "Gabriel Angelfire", oldb872HellSwarm: "Hell Swarm",
	} {
		effectstest.CmdrB21AssertFull(t, oracle, name)
	}
}

func oldb872Size(t *testing.T, g *game.Game, id uuid.UUID, p, tough int) {
	t.Helper()
	if gp, gt := effectstest.PtOf(t, g, id); gp != p || gt != tough {
		t.Errorf("creature is %d/%d, want %d/%d", gp, gt, p, tough)
	}
}

// oldb872Push puts a creature or permanent on the battlefield with the given
// oracle id, size, mana cost and colors.
func oldb872Push(g *game.Game, owner uuid.UUID, name, typeLine, oracle, manaCost string, p, tough int, colors ...string) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: typeLine, OracleID: oracle, ManaCost: manaCost,
		Power: p, Toughness: tough, Colors: colors, Owner: owner, Controller: owner,
	})
}

func TestOldB872ShieldWallPumpsOnlyYourCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	effectstest.CastCatalogSpell(t, g, "Shield Wall", "Instant", oldb872ShieldWall, nil)
	effectstest.PassPriorityAroundTable(t, g)
	oldb872Size(t, g, mine, 2, 4)
	oldb872Size(t, g, theirs, 2, 2)
	late := effectstest.B12Creature(g, me.ID, "Late", "Creature — Bear", 2, 2)
	oldb872Size(t, g, late, 2, 2)
	effectstest.RunCleanup(t, g)
	effectstest.DiscardIfOwed(t, g)
	oldb872Size(t, g, mine, 2, 2)
}

func TestOldB872BeastsOfBogardanGrowWhileAnOpponentControlsANontokenWhitePermanent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	beasts := oldb872Push(g, me.ID, "Beasts of Bogardan", "Creature — Beast", oldb872Beasts, "{4}{R}", 3, 3, "R")
	oldb872Size(t, g, beasts, 3, 3)
	if !effectstest.HasKeywordOnBattlefield(t, g, beasts, "protection from red") {
		t.Error("no protection from red")
	}
	oldb872Push(g, opp.ID, "White Token", "Token Creature — Soldier", "", "", 1, 1, "W")
	oldb872Size(t, g, beasts, 3, 3)
	oldb872Push(g, me.ID, "My White", "Creature — Soldier", "", "", 1, 1, "W")
	oldb872Size(t, g, beasts, 3, 3)
	oldb872Push(g, opp.ID, "Their White", "Creature — Soldier", "", "", 1, 1, "W")
	oldb872Size(t, g, beasts, 4, 4)
}

func TestOldB872KoboldDrillSergeantPumpsOtherKoboldsYouControl(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	sergeant := oldb872Push(g, me.ID, "Kobold Drill Sergeant", "Creature — Kobold Soldier", oldb872Sergeant, "{1}{R}", 1, 2, "R")
	mine := effectstest.B12Creature(g, me.ID, "My Kobold", "Creature — Kobold", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 1, 1)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Kobold", "Creature — Kobold", 1, 1)
	oldb872Size(t, g, sergeant, 1, 2)
	oldb872Size(t, g, mine, 1, 2)
	oldb872Size(t, g, bear, 1, 1)
	oldb872Size(t, g, theirs, 1, 1)
	if !effectstest.HasKeywordOnBattlefield(t, g, mine, "trample") {
		t.Error("another Kobold you control has no trample")
	}
	if effectstest.HasKeywordOnBattlefield(t, g, sergeant, "trample") || effectstest.HasKeywordOnBattlefield(t, g, theirs, "trample") {
		t.Error("the Sergeant itself or an opposing Kobold has trample")
	}
}

func TestOldB872GreatDefenderAddsManaValueToToughness(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	costly := oldb872Push(g, me.ID, "Costly", "Creature — Ogre", "", "{2}{G}{G}", 3, 3, "G")
	effectstest.AdvanceToMain(t, g)
	effectstest.CastCatalogSpell(t, g, "Great Defender", "Instant", oldb872Defender, []game.TargetRef{{Kind: game.TargetCard, ID: costly}})
	effectstest.PassPriorityAroundTable(t, g)
	oldb872Size(t, g, costly, 3, 7)
	effectstest.RunCleanup(t, g)
	effectstest.DiscardIfOwed(t, g)
	oldb872Size(t, g, costly, 3, 3)
}

const oldb872TestAura = "test-s82-old-b872-aura"

func TestOldB872RabidWombatGrowsForEachAttachedAura(t *testing.T) {
	effectstest.RegisterForTest(t, effects.Spec{OracleID: oldb872TestAura, Name: "Test Aura", Targets: effects.EnchantCreature()})
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	wombat := oldb872Push(g, me.ID, "Rabid Wombat", "Creature — Wombat", oldb872Wombat, "{2}{G}{G}", 0, 1, "G")
	oldb872Size(t, g, wombat, 0, 1)
	if !effectstest.HasKeywordOnBattlefield(t, g, wombat, "vigilance") {
		t.Error("no vigilance")
	}
	effectstest.Enchant(t, g, "Test Aura", oldb872TestAura, wombat)
	oldb872Size(t, g, wombat, 2, 3)
	effectstest.Enchant(t, g, "Test Aura", oldb872TestAura, wombat)
	oldb872Size(t, g, wombat, 4, 5)
	other := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.Enchant(t, g, "Test Aura", oldb872TestAura, other)
	oldb872Size(t, g, wombat, 4, 5)
}

func TestOldB872FortifiedAreaPumpsAndGrantsBandingToYourWalls(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Fortified Area", "Enchantment", oldb872Fortified, false)
	wall := effectstest.B12Creature(g, me.ID, "Wall", "Creature — Wall", 0, 4)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Wall", "Creature — Wall", 0, 4)
	oldb872Size(t, g, wall, 1, 4)
	oldb872Size(t, g, bear, 2, 2)
	oldb872Size(t, g, theirs, 0, 4)
	if !effectstest.HasKeywordOnBattlefield(t, g, wall, "banding") {
		t.Error("your Wall has no banding")
	}
	if effectstest.HasKeywordOnBattlefield(t, g, bear, "banding") || effectstest.HasKeywordOnBattlefield(t, g, theirs, "banding") {
		t.Error("a non-Wall or an opposing Wall has banding")
	}
}

func TestOldB872VampireBatsPumpsAtMostTwiceEachTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bats := oldb872Push(g, me.ID, "Vampire Bats", "Creature — Bat", oldb872Bats, "{B}", 0, 1, "B")
	effectstest.AdvanceToMain(t, g)
	for i := 1; i <= 2; i++ {
		effectstest.PayMana(t, g, me, "{B}")
		if err := g.ActivateCatalogAbility(me.ID, bats, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
			t.Fatalf("activation %d: %v", i, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	oldb872Size(t, g, bats, 2, 1)
	effectstest.PayMana(t, g, me, "{B}")
	if err := g.ActivateCatalogAbility(me.ID, bats, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("a third activation in one turn was allowed")
	}
}

func TestOldB872GabrielAngelfireGainsTheChosenAbilityUntilItsNextUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	gabriel := oldb872Push(g, me.ID, "Gabriel Angelfire", "Legendary Creature — Angel", oldb872Gabriel, "{3}{G}{G}{W}{W}", 4, 4, "G", "W")
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.LatestOptionPickFor(g, me.ID)
	if pick == nil || len(pick.PickOptions) != 4 {
		t.Fatalf("prompt %+v, want a choice of four abilities", pick)
	}
	if err := g.ResolveOptionPick(pick.ID, me.ID, 3); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasKeywordOnBattlefield(t, g, gabriel, "rampage 3") {
		t.Fatal("Gabriel did not gain rampage 3")
	}
	if effectstest.HasKeywordOnBattlefield(t, g, gabriel, "flying") {
		t.Error("Gabriel gained an ability that was not chosen")
	}
	// Through the opponent's turn, then it ends as the next upkeep begins.
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	if !effectstest.HasKeywordOnBattlefield(t, g, gabriel, "rampage 3") {
		t.Error("the ability ended before Gabriel's controller's next upkeep")
	}
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	if effectstest.HasKeywordOnBattlefield(t, g, gabriel, "rampage 3") {
		t.Error("the ability outlasted the next upkeep")
	}
}

func TestOldB872HellSwarmShrinksEveryCreaturesPower(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Ogre", 3, 3)
	zero := effectstest.B12Creature(g, opp.ID, "Zero", "Creature — Wall", 0, 4)
	effectstest.AdvanceToMain(t, g)
	effectstest.CastCatalogSpell(t, g, "Hell Swarm", "Instant", oldb872HellSwarm, nil)
	effectstest.PassPriorityAroundTable(t, g)
	oldb872Size(t, g, mine, 1, 2)
	oldb872Size(t, g, theirs, 2, 3)
	if p, _ := effectstest.PtOf(t, g, zero); p > 0 {
		t.Errorf("a 0-power creature has power %d", p)
	}
}
