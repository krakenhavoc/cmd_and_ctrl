package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b875_test.go — Legends, S82 OLD batch 875 (#5639): each test plays the
// real catalog entry through the real cast, activation, combat and trigger paths.
// (Wall of Shadows and Firestorm Phoenix are skipped, see the commit.)

const (
	oldB875Dust      = "14895574-9c87-4e80-9bc9-cc3dd22a42b8"
	oldB875Caltrops  = "20fa17d4-9c3e-470b-9993-a4a2799e33d1"
	oldB875Tombstone = "2412a8a2-d028-44f1-8979-add9ec953759"
	oldB875UrDrago   = "537162d5-a2c2-4ad4-9fae-d2ec7a269dcc"
	oldB875Livonya   = "57f2aa02-f5f3-42a5-939d-5cc94200951e"
	oldB875Overlord  = "5839bc83-868e-402a-9233-ad3d2871ac6d"
	oldB875Magnus    = "59258149-1c18-421b-b940-d0aa29da572a"
	oldB875Wurm      = "5948381a-419d-4b8b-8ea2-ea623cb0d606"
	oldB875Vapor     = "7d08d128-863c-4cca-837f-847ff44acef5"
	oldB875Bartel    = "9beccf09-c024-408b-9f84-fe2c7462babb"
	oldB875Putrid    = "e31d4be7-cd24-4287-b8ca-66f8612731a6"
	oldB875Gosta     = "fb966147-1d60-4150-b4e7-acf301b2d067"
)

func TestOldB875EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldB875Dust: "Wall of Dust", oldB875Caltrops: "Wall of Caltrops", oldB875Tombstone: "Wall of Tombstones",
		oldB875UrDrago: "Ur-Drago", oldB875Livonya: "Livonya Silone", oldB875Overlord: "Kobold Overlord",
		oldB875Magnus: "Lord Magnus", oldB875Wurm: "Elder Land Wurm", oldB875Vapor: "Wall of Vapor",
		oldB875Bartel: "Bartel Runeaxe", oldB875Putrid: "Wall of Putrid Flesh", oldB875Gosta: "Gosta Dirk",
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

func TestOldB875PrintedKeywords(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	for _, tc := range []struct {
		name, oracle, typeLine string
		kws                    []string
	}{
		{"Ur-Drago", oldB875UrDrago, "Legendary Creature — Elemental", []string{"first strike"}},
		{"Gosta Dirk", oldB875Gosta, "Legendary Creature — Human Warrior", []string{"first strike"}},
		{"Lord Magnus", oldB875Magnus, "Legendary Creature — Human Druid", []string{"first strike"}},
		{"Livonya Silone", oldB875Livonya, "Legendary Creature — Human Warrior", []string{"first strike", "legendary landwalk"}},
		{"Kobold Overlord", oldB875Overlord, "Creature — Kobold", []string{"first strike"}},
		{"Bartel Runeaxe", oldB875Bartel, "Legendary Creature — Giant Warrior", []string{"vigilance"}},
		{"Wall of Putrid Flesh", oldB875Putrid, "Creature — Wall", []string{"defender", "protection from white"}},
		{"Elder Land Wurm", oldB875Wurm, "Creature — Dragon Wurm", []string{"defender", "trample"}},
	} {
		id := effectstest.B12Push(g, me.ID, tc.name, tc.typeLine, tc.oracle, 2, 2)
		for _, kw := range tc.kws {
			if !effectstest.HasEffectiveKeyword(t, g, id, kw) {
				t.Errorf("%s does not have %s", tc.name, kw)
			}
		}
	}
}

func TestOldB875KoboldOverlordGivesFirstStrikeToOtherKoboldsYouControl(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	lord := effectstest.B12Push(g, me.ID, "Kobold Overlord", "Creature — Kobold", oldB875Overlord, 1, 2)
	mine := effectstest.B12Creature(g, me.ID, "My Kobold", "Creature — Kobold", 1, 1)
	other := effectstest.B12Creature(g, me.ID, "My Goblin", "Creature — Goblin", 1, 1)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Kobold", "Creature — Kobold", 1, 1)
	if !effectstest.HasEffectiveKeyword(t, g, mine, "first strike") {
		t.Error("another Kobold you control lacks first strike")
	}
	if effectstest.HasEffectiveKeyword(t, g, other, "first strike") || effectstest.HasEffectiveKeyword(t, g, theirs, "first strike") {
		t.Error("a non-Kobold or an opponent's Kobold has first strike")
	}
	_ = lord
}

func oldB875Walkers(t *testing.T, walk, land, landType string, waiver bool, waiverOracle, waiverName string) (blocked bool) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	walker := effectstest.Pr7bCreature(g, me.ID, "Walker", 2, "{1}", []string{"B"}, walk)
	effectstest.BlbB1Push(g, opp.ID, land, landType, "", 0, 0)
	blocker := effectstest.B16Creature(g, opp.ID, "Blocker", "Creature — Bear", 2, 2, "G")
	if waiver {
		effectstest.B12Push(g, opp.ID, waiverName, "Legendary Creature — Human", waiverOracle, 4, 4)
	}
	effectstest.AdvanceToMain(t, g)
	effectstest.DeclareAttack(t, g, opp.ID, walker)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	return g.DeclareBlocker(blocker, walker) == nil
}

func TestOldB875WalkWaiversLetTheListedWalkersBeBlocked(t *testing.T) {
	for _, tc := range []struct {
		name, oracle, walk, land, landType string
	}{
		{"Ur-Drago", oldB875UrDrago, "swampwalk", "Swamp", "Basic Land — Swamp"},
		{"Gosta Dirk", oldB875Gosta, "islandwalk", "Island", "Basic Land — Island"},
		{"Lord Magnus", oldB875Magnus, "plainswalk", "Plains", "Basic Land — Plains"},
		{"Lord Magnus", oldB875Magnus, "forestwalk", "Forest", "Basic Land — Forest"},
	} {
		if oldB875Walkers(t, tc.walk, tc.land, tc.landType, false, "", "") {
			t.Errorf("without %s a %s attacker was blocked by a player with the land", tc.name, tc.walk)
		}
		if !oldB875Walkers(t, tc.walk, tc.land, tc.landType, true, tc.oracle, tc.name) {
			t.Errorf("with %s a %s attacker could not be blocked", tc.name, tc.walk)
		}
	}
	// Lord Magnus does not waive swampwalk.
	if oldB875Walkers(t, "swampwalk", "Swamp", "Basic Land — Swamp", true, oldB875Magnus, "Lord Magnus") {
		t.Error("Lord Magnus waived swampwalk")
	}
}

func TestOldB875WallsOfVaporAndPutridFleshPreventTheNamedDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	vapor := effectstest.B12Push(g, me.ID, "Wall of Vapor", "Creature — Wall", oldB875Vapor, 0, 3)
	putrid := effectstest.B12Push(g, me.ID, "Wall of Putrid Flesh", "Creature — Wall", oldB875Putrid, 2, 4)
	blocked := effectstest.B12Creature(g, opp.ID, "Blocked Bear", "Creature — Bear", 2, 2)
	free := effectstest.B12Creature(g, opp.ID, "Free Bear", "Creature — Bear", 2, 2)
	enchanted := effectstest.B12Creature(g, opp.ID, "Enchanted Bear", "Creature — Bear", 2, 2)
	effectstest.CrtBlock(g, vapor, blocked, me.ID)
	effectstest.Damage(t, g, blocked, vapor, 2)
	if got := effectstest.DamageOn(t, g, vapor); got != 0 {
		t.Errorf("a creature the Wall of Vapor blocks dealt it %d", got)
	}
	effectstest.Damage(t, g, free, vapor, 2)
	if got := effectstest.DamageOn(t, g, vapor); got != 2 {
		t.Errorf("a creature it is not blocking dealt it %d, want 2", got)
	}
	// An Aura on a creature makes it "enchanted".
	g.WithWriteLock(func() {
		g.Battlefield.Cards = append(g.Battlefield.Cards, game.Card{
			InstanceID: uuid.New(), Name: "Test Aura", TypeLine: "Enchantment — Aura", Owner: opp.ID, Controller: opp.ID,
			AttachedTo: game.TargetRef{Kind: game.TargetCard, ID: enchanted},
		})
	})
	effectstest.Damage(t, g, enchanted, putrid, 2)
	if got := effectstest.DamageOn(t, g, putrid); got != 0 {
		t.Errorf("an enchanted creature dealt the Wall of Putrid Flesh %d", got)
	}
	effectstest.Damage(t, g, free, putrid, 2)
	if got := effectstest.DamageOn(t, g, putrid); got != 2 {
		t.Errorf("an unenchanted creature dealt it %d, want 2", got)
	}
}

func TestOldB875WallOfTombstonesSetsItsBaseToughnessEachUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	wall := effectstest.B12Push(g, me.ID, "Wall of Tombstones", "Creature — Wall", oldB875Tombstone, 0, 1)
	effectstest.GraveyardCardOf(g, me, "Dead Bear", "Creature — Bear", "", "")
	effectstest.GraveyardCardOf(g, me, "Dead Elf", "Creature — Elf", "", "")
	effectstest.GraveyardCardOf(g, me, "Dead Spell", "Sorcery", "", "")
	effectstest.BeginUpkeep(t, g, me.ID)
	c, _ := g.LookupCardForEffect(wall)
	if got := c.Effective().Toughness; got != 3 {
		t.Errorf("toughness %d, want 3 (1 plus two creature cards)", got)
	}
	effectstest.GraveyardCardOf(g, me, "Dead Cat", "Creature — Cat", "", "")
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if c, _ = g.LookupCardForEffect(wall); c.Effective().Toughness != 4 {
		t.Errorf("toughness %d after another upkeep, want 4 (it lasts indefinitely and is reset)", c.Effective().Toughness)
	}
}

func oldB875BlockSetup(t *testing.T, oracle, name, typeLine string) (*game.Game, uuid.UUID, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	attacker := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 2, 2)
	blocker := effectstest.B12Push(g, opp.ID, name, typeLine, oracle, 1, 4)
	effectstest.AdvanceToMain(t, g)
	effectstest.DeclareAttack(t, g, opp.ID, attacker)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(blocker, attacker); err != nil {
		t.Fatalf("block: %v", err)
	}
	effectstest.FinishBlockDeclarations(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	return g, attacker, blocker, opp.ID
}

func TestOldB875WallOfDustStopsTheBlockedCreatureAttackingNextTurn(t *testing.T) {
	g, attacker, _, _ := oldB875BlockSetup(t, oldB875Dust, "Wall of Dust", "Creature — Wall")
	if effectstest.RestrictionsOf(t, g, attacker)&game.CantAttack == 0 {
		t.Fatal("the blocked creature is not barred from attacking")
	}
	// It is the attacker's controller's NEXT turn that is covered, not this one's remainder.
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	if effectstest.RestrictionsOf(t, g, attacker)&game.CantAttack == 0 {
		t.Error("the bar ended before its controller's next turn")
	}
}

func TestOldB875ElderLandWurmLosesDefenderWhenItBlocks(t *testing.T) {
	g, _, wurm, _ := oldB875BlockSetup(t, oldB875Wurm, "Elder Land Wurm", "Creature — Dragon Wurm")
	if effectstest.HasEffectiveKeyword(t, g, wurm, "defender") {
		t.Error("the Wurm still has defender after blocking")
	}
	if !effectstest.HasEffectiveKeyword(t, g, wurm, "trample") {
		t.Error("the Wurm lost trample")
	}
}

func TestOldB875WallOfCaltropsGainsBandingOnlyWhenBlockedByWallsAlone(t *testing.T) {
	for _, tc := range []struct {
		name     string
		other    string
		wantBand bool
	}{
		{"another Wall", "Creature — Wall", true},
		{"a non-Wall", "Creature — Bear", false},
	} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		attacker := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 2, 2)
		caltrops := effectstest.B12Push(g, opp.ID, "Wall of Caltrops", "Creature — Wall", oldB875Caltrops, 2, 1)
		other := effectstest.B12Creature(g, opp.ID, "Other Blocker", tc.other, 1, 1)
		effectstest.AdvanceToMain(t, g)
		effectstest.DeclareAttack(t, g, opp.ID, attacker)
		effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
		if err := g.DeclareBlocker(other, attacker); err != nil {
			t.Fatalf("%s: block: %v", tc.name, err)
		}
		if err := g.DeclareBlocker(caltrops, attacker); err != nil {
			t.Fatalf("%s: block: %v", tc.name, err)
		}
		effectstest.FinishBlockDeclarations(t, g)
		effectstest.PassPriorityAroundTable(t, g)
		if got := effectstest.HasEffectiveKeyword(t, g, caltrops, "banding"); got != tc.wantBand {
			t.Errorf("blocked with %s: banding %v, want %v", tc.name, got, tc.wantBand)
		}
	}
}
