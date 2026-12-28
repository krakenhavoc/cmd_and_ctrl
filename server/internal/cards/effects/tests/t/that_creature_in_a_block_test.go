package testst

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// that_creature_in_a_block_test.go: "whenever this creature blocks or becomes
// blocked by a creature, <do something to> that creature" names the object in
// the block. One that left and came back while the trigger, or its end of
// combat half, waited is a new object (CR 400.7) and is left alone.

// blockPairCard is a card whose trigger is about the other creature of a block.
type blockPairCard struct {
	name, typeLine, oracle string
	blocks, blocked        bool   // which side of the block the trigger watches
	foe                    string // the other creature's type line, a Bear by default
	colors                 []string
	attached               string // the type line of the creature this is attached to

	// The card isn't one of the two creatures: it watches a block of its
	// controller's creature (the foe), and may be attached to it.
	watches, onFoe bool
	fighterColors  []string // the other creature of a watched block
	twoBlockers    bool
	goads          bool // the card's attack trigger wants a target first
	optional       bool // the trigger asks a "you may"
	tapped         bool // the new object is tapped, for a trigger that untaps
}

var blockPairCards = []blockPairCard{
	{name: "Tolarian Entrancer", oracle: "50c8c7e2-1b45-44b2-a50b-3b514d4c4c42", blocked: true},
	{name: "Ogre Leadfoot", oracle: "17e00d6e-c57d-48ea-a1a1-0c1097083851", blocked: true, foe: "Artifact Creature — Golem"},
	{name: "Acolyte of the Inferno", oracle: "35bf67e0-8141-4664-b762-2c613353e1eb", blocked: true},
	{name: "Aisling Leprechaun", oracle: "5456f00c-0bef-4c14-902f-f5c14475f284", blocks: true, blocked: true},
	{name: "Catacomb Dragon", oracle: "a5e9f72b-7628-4265-8b43-592a0bf678b3", blocked: true},
	{name: "Elven Warhounds", oracle: "ae997fee-2c1f-43c8-9dba-8b409d8e449e", blocked: true},
	{name: "Engulfing Slagwurm", oracle: "0340cfcb-fc96-40d2-8175-31a0093615bb", blocks: true, blocked: true},
	{name: "Evil Eye of Urborg", typeLine: "Creature — Eye", oracle: "752b5a97-e2f7-43c0-b8c8-2c1efbbfbd2a", blocked: true},
	{name: "Extraction Integrant", typeLine: "Artifact Creature — Robot", oracle: "24964ce8-1eec-49b3-9db1-b895bc686ec5", blocked: true, twoBlockers: true},
	{name: "Flailing Drake", oracle: "93b6a170-a816-4556-aa27-a729231715e7", blocks: true, blocked: true},
	{name: "Grasping Giant", oracle: "d601a28d-a02f-45eb-9dab-a3cf50a87ca4", blocked: true},
	{name: "Assembled Alphas", oracle: "151a681d-a350-4d1d-86cd-b80d58602810", blocks: true, blocked: true},
	{name: "Ashmouth Hound", oracle: "d40fd63b-f55d-49f6-b4e5-a8d00f22e8e1", blocks: true, blocked: true},
	{name: "Inferno Elemental", oracle: "287cb63c-d52d-4871-83d1-792a41ae7adc", blocks: true, blocked: true},
	{name: "Kolaghan Aspirant", oracle: "334178f6-cf4b-4ea6-a24f-c7375d1b38de", blocked: true},
	{name: "Ornery Goblin", oracle: "cbd4e160-9eb1-42de-aee8-6f1d1398f633", blocks: true, blocked: true},
	{name: "Skewer Slinger", oracle: "2e8433a2-ad71-4d30-84fe-12b709197824", blocks: true, blocked: true},
	{name: "Phyrexian Reaper", oracle: "245c3681-fc47-47fe-b6e5-34c96315c135", blocked: true, colors: []string{"G"}},
	{name: "Phyrexian Slayer", oracle: "da74cb57-f6de-4d05-a339-6412beb8df25", blocked: true, colors: []string{"W"}},
	{name: "Kessig Forgemaster", oracle: "b0d66546-c6a3-4052-b86e-98c3c2ab44b3", blocks: true, blocked: true},
	{name: "Quagmire Lamprey", oracle: "f5b374d8-bf22-44f7-a18a-18c096a84640", blocked: true},
	{name: "Somberwald Vigilante", oracle: "31c77036-8627-476a-996b-2a6b005c9e12", blocked: true},
	{name: "Sylvan Basilisk", oracle: "4f348e7a-fe13-4621-bd88-5d2fb5b597f2", blocked: true},
	{name: "Witherscale Wurm", oracle: "37b7f044-f57b-4d13-82be-46fd01f1dba6", blocks: true, blocked: true},
	{name: "Mindbender Spores", oracle: "0e3b7ec1-3760-4ac4-81ef-1ab389392f1b", blocks: true},
	{name: "Wall of Frost", oracle: "741e4f32-0587-40fa-a73d-5bcf66b52348", blocks: true},
	{name: "Lim-Dûl's Cohort", oracle: "1e3b97d2-8fda-4510-9697-f36ca9ca2ab0", blocks: true, blocked: true},
	{name: "Dream Fighter", oracle: "ea8d1c55-e045-4a3f-92f0-4ecd86362b97", blocks: true, blocked: true},
	{name: "Loyal Sentry", oracle: "54b1a496-1f8e-4581-8260-bad57b25c6e3", blocks: true},
	// At end of combat.
	{name: "Dread Specter", oracle: "da21c21c-88d8-4a93-b2b4-6d7bb28959c9", blocks: true, blocked: true},
	{name: "Venomous Dragonfly", oracle: "8e3e5264-d472-41ce-ad65-a53f8b24fc40", blocks: true, blocked: true},
	{name: "Deathgazer", oracle: "0f772f35-6d98-4ac8-88e5-02539737078b", blocks: true, blocked: true},
	{name: "Basalt Golem", oracle: "9155f78e-0ccc-4e08-ae79-ef5b2db1183f", blocked: true},
	{name: "Sawtooth Ogre", oracle: "473c9f27-2091-4d87-b279-64b3662c9af8", blocks: true, blocked: true},
	{name: "Wall of Tears", oracle: "5825d718-6a32-4f4c-9b56-1a50051cfe28", blocks: true},
	{name: "Infernal Medusa", oracle: "2cf5ce1f-d5f6-44cd-96e5-87d990d7e770", blocks: true, blocked: true},
	// Watching from outside the block. "blocks" is still the fighter's side.
	{name: "Dwindle", typeLine: "Enchantment — Aura", oracle: "48a8fce6-b493-4b1d-8ac8-2a4f4b4781b5", blocked: true, watches: true, onFoe: true},
	{name: "Righteous Indignation", typeLine: "Enchantment", oracle: "97409c60-537e-4eeb-9d63-be0fde7e8284", blocked: true, watches: true, fighterColors: []string{"B"}},
	{name: "Bestial Fury", typeLine: "Enchantment — Aura", oracle: "dfc08963-132f-4ebf-9384-15d17d1098f7", blocks: true, watches: true, onFoe: true},
	{name: "Gift of the Woods", typeLine: "Enchantment — Aura", oracle: "491c6f69-9b75-4d5d-b41f-a14b2fbfdd07", blocks: true, blocked: true, watches: true, onFoe: true},
	{name: "Hedron Blade", typeLine: "Artifact — Equipment", oracle: "cf7ca005-410d-40c8-aae4-89f41f81848b", blocks: true, watches: true, onFoe: true},
	{name: "Seifer, Balamb Rival", oracle: "417b9d9c-0a67-4554-a275-a6ae15a04bfb", blocks: true, watches: true, twoBlockers: true, goads: true},
	{name: "Grazilaxx, Illithid Scholar", oracle: "d22ff377-d282-4a28-9dce-96f25913dc96", blocks: true, watches: true, optional: true},
	{name: "Gustcloak Savior", oracle: "3d5205ad-6fd0-4afc-b817-c86b6bddb325", blocks: true, watches: true, optional: true, tapped: true},
	// Attached.
	{name: "Dead-Iron Sledge", typeLine: "Artifact — Equipment", oracle: "e1ee79de-e4c3-48f9-87a7-18f72e2f6116", blocks: true, blocked: true, attached: "Creature — Bear"},
	{name: "Barrow-Blade", typeLine: "Artifact — Equipment", oracle: "867c5592-50d5-420c-ac71-50014bc390eb", blocks: true, blocked: true, attached: "Creature — Bear"},
}

// setUpBlock puts the card on `side` of a block with a 4/20 and locks the
// block in, with the trigger on the stack. The other creature has no power, so
// combat damage doesn't mark the 4/20.
func setUpBlock(t *testing.T, c blockPairCard, sourceBlocks bool) (g *game.Game, foe uuid.UUID, foeOwner *game.Player) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	mine, theirs := me, opp
	if sourceBlocks {
		mine, theirs = opp, me
	}
	foeType := c.foe
	if foeType == "" {
		foeType = "Creature — Bear"
	}
	foe = effectstest.PushTestPermanent(g, theirs.ID, game.Card{Name: "Foe", TypeLine: foeType, Power: 4, Toughness: 20, Colors: c.colors, Keywords: []string{"reach"}})
	typeLine := c.typeLine
	if typeLine == "" {
		typeLine = "Creature — Test"
	}
	sourceOwner := mine
	if c.watches {
		sourceOwner = theirs
	}
	source := effectstest.B12Push(g, sourceOwner.ID, c.name, typeLine, c.oracle, 0, 30)
	fighter := source
	if c.watches || c.attached != "" {
		fighterType := c.attached
		if fighterType == "" {
			fighterType = "Creature — Bear"
		}
		fighter = effectstest.PushTestPermanent(g, mine.ID, game.Card{Name: "Fighter", TypeLine: fighterType, Toughness: 30, Colors: c.fighterColors, Keywords: []string{"reach"}})
	}
	host := uuid.Nil
	switch {
	case c.onFoe:
		host = foe
	case c.attached != "":
		host = fighter
	}
	if host != uuid.Nil {
		g.WithWriteLock(func() {
			if err := g.AttachForEffect(source, game.TargetRef{Kind: game.TargetCard, ID: host}); err != nil {
				t.Fatalf("attach: %v", err)
			}
		})
	}
	attacker, blockers := fighter, []uuid.UUID{foe}
	if sourceBlocks {
		attacker, blockers = foe, []uuid.UUID{fighter}
	}
	if c.twoBlockers {
		blockers = append(blockers, effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Second Blocker", TypeLine: "Creature — Bear", Toughness: 30}))
	}
	effectstest.DeclareAttack(t, g, opp.ID, attacker)
	if c.goads {
		effectstest.AnswerTriggerTargets(t, g, sourceOwner.ID, fighter)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	var blocks []game.BlockDeclaration
	for _, blocker := range blockers {
		blocks = append(blocks, game.BlockDeclaration{Blocker: blocker, Attacker: attacker})
	}
	if err := g.DeclareBlockers(blocks); err != nil {
		t.Fatalf("block: %v", err)
	}
	effectstest.LockInBlocks(t, g)
	if effectstest.StackFullyEmpty(g) {
		t.Fatal("setup: the block triggered nothing")
	}
	return g, foe, theirs
}

// resolveBlockTrigger resolves it, saying yes to a "you may". The controller
// of a watching card is the foe's.
func resolveBlockTrigger(t *testing.T, g *game.Game, c blockPairCard, foeOwner *game.Player) {
	t.Helper()
	if c.optional {
		effectstest.AnswerLatestTriggerPrompt(t, g, foeOwner.ID, true)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

// diesAndIsReanimated destroys a creature and returns its card to the
// battlefield under `to`'s control: the same card, a new object.
func diesAndIsReanimated(t *testing.T, g *game.Game, to, id uuid.UUID) {
	t.Helper()
	was := effectstest.ObjectOf(t, g, id)
	g.WithWriteLock(func() {
		if err := g.SacrificePermanentForEffect(id); err != nil {
			t.Fatalf("sacrifice: %v", err)
		}
		if err := g.ReturnFromGraveyardToBattlefieldKeyedForEffect(id, to, false, game.KeyedTail{}); err != nil {
			t.Fatalf("return: %v", err)
		}
	})
	// What was attached to the first object falls off (CR 704.5m, 704.5n)
	// before anyone can act.
	g.RunStateChecksForTest()
	if effectstest.ObjectOf(t, g, id) == was {
		t.Fatal("setup: the creature is still the same object")
	}
}

// asSeen is everything the table can tell about a permanent, plus the
// effects that name it.
func asSeen(t *testing.T, g *game.Game, id uuid.UUID) string {
	t.Helper()
	if !g.Battlefield.Contains(id) {
		return "not on the battlefield"
	}
	c := effectstest.LayeredCard(t, g, id)
	info, _ := g.PermanentForEffect(game.ObjectRef{ID: id, Epoch: c.ObjectEpoch})
	out, err := json.Marshal(struct {
		Permanent game.PermanentInfo
		Skips     []game.UntapSkip
	}{info, c.NextUntapSkips})
	if err != nil {
		t.Fatal(err)
	}
	seen := string(out)
	for _, e := range g.ScopedEffects {
		for _, a := range e.Affected {
			if a.ID == id {
				seen += " + " + e.Label
			}
		}
	}
	return seen
}

func eachBlockPairSide(t *testing.T, run func(t *testing.T, c blockPairCard, sourceBlocks bool)) {
	for _, c := range blockPairCards {
		if c.blocks {
			t.Run(c.name+"/blocks", func(t *testing.T) { run(t, c, true) })
		}
		if c.blocked {
			t.Run(c.name+"/becomes blocked", func(t *testing.T) { run(t, c, false) })
		}
	}
}

// The card's own trigger is the only thing here that changes the creature: the
// control. With nothing in response, the same block does.
func TestABlockTriggerReachesTheCreatureInTheBlock(t *testing.T) {
	eachBlockPairSide(t, func(t *testing.T, c blockPairCard, sourceBlocks bool) {
		g, foe, owner := setUpBlock(t, c, sourceBlocks)
		if c.tapped {
			g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, foe).Tapped = true })
		}
		before := asSeen(t, g, foe)
		resolveBlockTrigger(t, g, c, owner)
		if asSeen(t, g, foe) != before {
			return
		}
		effectstest.AdvanceTo(t, g, game.StepEndCombat)
		effectstest.PassPriorityAroundTable(t, g)
		if asSeen(t, g, foe) == before {
			t.Error("the trigger did nothing to the creature in the block")
		}
	})
}

func TestABlockTriggerLeavesACreatureThatCameBackAlone(t *testing.T) {
	eachBlockPairSide(t, func(t *testing.T, c blockPairCard, sourceBlocks bool) {
		g, foe, owner := setUpBlock(t, c, sourceBlocks)
		diesAndIsReanimated(t, g, owner.ID, foe)
		if c.tapped {
			g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, foe).Tapped = true })
		}
		before := asSeen(t, g, foe)
		resolveBlockTrigger(t, g, c, owner)
		if after := asSeen(t, g, foe); after != before {
			t.Fatalf("the new object was changed as the trigger resolved:\n before %s\n after  %s", before, after)
		}
		effectstest.AdvanceTo(t, g, game.StepEndCombat)
		effectstest.PassPriorityAroundTable(t, g)
		if after := asSeen(t, g, foe); after != before {
			t.Fatalf("the new object was changed at end of combat:\n before %s\n after  %s", before, after)
		}
	})
}

func TestBattleCryLeavesABlockerThatCameBackAlone(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	attacker := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 0, 9)
	blocker := effectstest.B12Creature(g, opp.ID, "Blocker", "Creature — Bear", 0, 9)
	effectstest.CastCatalogSpell(t, g, "Battle Cry", "Instant", "b92afdba-5aea-42c8-bdd8-6ba5ff6cba4f", nil)
	effectstest.PassPriorityAroundTable(t, g)
	blockAndReturn(t, g, opp, attacker, blocker)
	effectstest.PassPriorityAroundTable(t, g)
	if _, tough := effectstest.EffectivePTOf(t, g, blocker); tough != 9 {
		t.Errorf("a creature that never blocked got the bonus: toughness %d, want 9", tough)
	}
}

func TestGoblinFlotillaLeavesABlockerThatCameBackAlone(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	flotilla := effectstest.B12Push(g, me.ID, "Goblin Flotilla", "Creature — Goblin", "014ca38f-d4ac-4417-bfa8-785a7d6fce43", 0, 9)
	blocker := effectstest.B12Creature(g, opp.ID, "Blocker", "Creature — Bear", 0, 9)
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPayUnless(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	blockAndReturn(t, g, opp, flotilla, blocker)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.HasKeywordOnBattlefield(t, g, blocker, "first strike") {
		t.Error("a creature that never blocked gained first strike")
	}
}

// Shape Stealer reads the creature it was in the block with: a 6/22 as it last
// existed, not the 4/20 its card is now (CR 608.2h).
func TestShapeStealerReadsTheCreatureThatWasInTheBlock(t *testing.T) {
	c := blockPairCard{name: "Shape Stealer", oracle: "fa9a6617-fd89-490e-9ca5-8e6da99d89ed"}
	for _, sourceBlocks := range []bool{true, false} {
		g, foe, owner := setUpBlock(t, c, sourceBlocks)
		g.WithWriteLock(func() {
			if _, err := g.AddCounterMustSettleNowForEffect(foe, game.CounterPlusOne, 2); err != nil {
				t.Fatal(err)
			}
		})
		diesAndIsReanimated(t, g, owner.ID, foe)
		effectstest.PassPriorityAroundTable(t, g)
		for _, p := range g.Battlefield.Cards {
			if p.Name != c.name {
				continue
			}
			if power, tough := effectstest.EffectivePTOf(t, g, p.InstanceID); power != 6 || tough != 22 {
				t.Errorf("blocks %v: Shape Stealer is %d/%d, want 6/22", sourceBlocks, power, tough)
			}
		}
	}
}

// "Destroy all Auras attached to that creature" and "destroy all Equipment
// attached to that creature at end of combat": what a new object has attached
// isn't on that creature.
func TestABlockTriggerLeavesWhatIsOnANewObjectAlone(t *testing.T) {
	for _, tc := range []struct{ name, oracle, gear string }{
		{"Treefolk Mystic", "68a6fd00-9cb0-4518-97aa-b7f475da58c1", "Enchantment — Aura"},
		{"Corrosive Ooze", "416cca4a-b1b2-49d5-9cac-ec347056bdb0", "Artifact — Equipment"},
	} {
		for _, flicker := range []bool{false, true} {
			g := effectstest.NewCatalogGame(t)
			me, opp := effectstest.SeatsForCombat(g)
			source := effectstest.B12Push(g, me.ID, tc.name, "Creature — Test", tc.oracle, 0, 30)
			foe := effectstest.B12Creature(g, opp.ID, "Foe", "Creature — Bear", 0, 30)
			attach := func() uuid.UUID {
				gear := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Gear", TypeLine: tc.gear})
				g.WithWriteLock(func() {
					if err := g.AttachForEffect(gear, game.TargetRef{Kind: game.TargetCard, ID: foe}); err != nil {
						t.Fatalf("attach: %v", err)
					}
				})
				return gear
			}
			gear := attach()
			block(t, g, opp, source, foe)
			if flicker {
				diesAndIsReanimated(t, g, opp.ID, foe)
				gear = attach()
			}
			effectstest.PassPriorityAroundTable(t, g)
			effectstest.AdvanceTo(t, g, game.StepEndCombat)
			effectstest.PassPriorityAroundTable(t, g)
			if got := g.Battlefield.Contains(gear); got != flicker {
				t.Errorf("%s, came back %v: what was attached is still there = %v", tc.name, flicker, got)
			}
		}
	}
}

// block has `attacker` attack `opp` and `blocker` block it.
func block(t *testing.T, g *game.Game, opp *game.Player, attacker, blocker uuid.UUID) {
	t.Helper()
	effectstest.DeclareAttack(t, g, opp.ID, attacker)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(blocker, attacker); err != nil {
		t.Fatalf("block: %v", err)
	}
	effectstest.LockInBlocks(t, g)
	if effectstest.StackFullyEmpty(g) {
		t.Fatal("setup: the block triggered nothing")
	}
}

// blockAndReturn is that block, with the blocker dying and coming back while
// the trigger waits.
func blockAndReturn(t *testing.T, g *game.Game, opp *game.Player, attacker, blocker uuid.UUID) {
	t.Helper()
	block(t, g, opp, attacker, blocker)
	diesAndIsReanimated(t, g, opp.ID, blocker)
}

func TestTheSphereLeavesABlockedCreatureThatCameBackAlone(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, effectstest.PlaneFixture{Oracle: "bc7a3c30-79af-4c60-83b7-8b1984a12e61", Name: "The Sphere", TypeLine: "Plane — Las Vegas"})
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%4]
	id := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventBecomesBlocked, Source: id, CardID: id, Target: id, Actor: opp.ID})
	})
	g.RunStateChecksForTest()
	diesAndIsReanimated(t, g, me.ID, id)
	effectstest.PassPriorityAroundTable(t, g)
	if power, tough := effectstest.EffectivePTOf(t, g, id); power != 2 || tough != 2 {
		t.Errorf("a creature that was never blocked is %d/%d, want 2/2", power, tough)
	}
}

// The same read on a tap: "whenever a land with a mine counter on it becomes
// tapped, destroy it" and "when enchanted land becomes tapped, destroy it".
func TestATapTriggerLeavesALandThatCameBackAlone(t *testing.T) {
	for _, comesBack := range []bool{false, true} {
		for _, name := range []string{"Mine Layer", "Blight"} {
			g := effectstest.NewCatalogGame(t)
			me, opp := effectstest.SeatsForCombat(g)
			effectstest.AdvanceToMain(t, g)
			land := effectstest.B12Permanent(g, opp.ID, "Their Land", "Land")
			if name == "Blight" {
				aura := effectstest.B12Push(g, me.ID, name, "Enchantment — Aura", "19066c43-eccd-461b-9695-c3fad95dc1da", 0, 0)
				g.WithWriteLock(func() {
					if err := g.AttachForEffect(aura, game.TargetRef{Kind: game.TargetCard, ID: land}); err != nil {
						t.Fatal(err)
					}
				})
			} else {
				effectstest.B12Push(g, me.ID, name, "Creature — Dwarf", "7cf29c48-ba07-4af3-b846-7f81046f4059", 1, 1)
				effectstest.SetCountersOn(g, land, map[string]int{"mine": 1})
			}
			g.WithWriteLock(func() {
				if err := g.TapTargetForEffect(land); err != nil {
					t.Fatal(err)
				}
			})
			if effectstest.StackFullyEmpty(g) {
				t.Fatalf("%s: setup: no trigger on the stack", name)
			}
			if comesBack {
				diesAndIsReanimated(t, g, opp.ID, land)
			}
			effectstest.PassPriorityAroundTable(t, g)
			if got := g.Battlefield.Contains(land); got != comesBack {
				t.Errorf("%s, came back %v: the land is on the battlefield = %v", name, comesBack, got)
			}
		}
	}
}

// A creature that is no longer attacking still has the defending player it had
// (CR 508.5): one that died after its trigger went on the stack asks, or hits,
// the player it was attacking.
func TestDefendingPlayerIsStillTheOneACreatureThatDiedWasAttacking(t *testing.T) {
	for _, comesBack := range []bool{false, true} {
		for _, name := range []string{"Sibilant Spirit", "Robber Fly"} {
			g := effectstest.NewCatalogGame(t)
			me, opp := effectstest.SeatsForCombat(g)
			effectstest.AdvanceToMain(t, g)
			oracle := map[string]string{"Sibilant Spirit": "9798d307-a44a-4f44-94c7-03e499b94962", "Robber Fly": "0d44d4f3-9713-4d18-a985-9e7ff0df85d3"}[name]
			id := effectstest.B12Push(g, me.ID, name, "Creature — Insect Spirit", oracle, 1, 9)
			effectstest.UntapForTest(g, id)
			blocker := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Flier", TypeLine: "Creature — Bird", Toughness: 9, Keywords: []string{"flying"}})
			if name == "Robber Fly" {
				block(t, g, opp, id, blocker)
			} else {
				effectstest.DeclareAttack(t, g, opp.ID, id)
			}
			if effectstest.StackFullyEmpty(g) {
				t.Fatalf("%s: setup: no trigger on the stack", name)
			}
			if comesBack {
				diesAndIsReanimated(t, g, me.ID, id)
			} else {
				g.WithWriteLock(func() {
					if err := g.SacrificePermanentForEffect(id); err != nil {
						t.Fatal(err)
					}
				})
			}
			hand := effectstest.HandCardForTest(opp, "Old Card", "Sorcery", "")
			effectstest.PassPriorityAroundTable(t, g)
			switch name {
			case "Sibilant Spirit":
				if effectstest.ConfirmChoiceFor(g, opp.ID) == nil {
					t.Errorf("%s, came back %v: the defending player was not offered the card", name, comesBack)
				}
			case "Robber Fly":
				if opp.Hand.Contains(hand) {
					t.Errorf("%s, came back %v: the defending player did not discard", name, comesBack)
				}
			}
		}
	}
}
