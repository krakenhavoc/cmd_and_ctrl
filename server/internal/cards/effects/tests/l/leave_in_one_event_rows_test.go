package testsl

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// One row per card for "all of them at once" (CR 608.2f, #9112). Every
// permanent that leaves is a token with Nadier's Nightblade's ability,
// "whenever a token you control leaves the battlefield … you gain 1 life". Each
// of n that leave together sees all n go (CR 603.10a), so their controller
// gains n times n. One at a time it is less.

const (
	oneEventCreature    = "Token Creature — Elf Warrior"
	oneEventArtifact    = "Token Artifact"
	oneEventEnchantment = "Token Enchantment"
	oneEventLand        = "Token Land"
	oneEventWall        = "Token Creature — Wall"
	oneEventEquipment   = "Token Artifact — Equipment"
)

func oneEventWatcher(t *testing.T, g *game.Game, seat *game.Player, c game.Card) uuid.UUID {
	t.Helper()
	c.InstanceID, c.Name, c.OracleID = uuid.New(), "Nadier's Nightblade", lastHostOracle(t, "Nadier's Nightblade")
	c.Power, c.Toughness, c.Owner, c.Controller = 1, 3, seat.ID, seat.ID
	return effectstest.PushBattlefieldCardWithTimestamp(g, c)
}

// oneEventCheck resolves what is on the stack: every watcher has left and
// `seat` gained n times n life since `before`.
func oneEventCheck(t *testing.T, g *game.Game, name string, seat *game.Player, before int, ids []uuid.UUID) {
	t.Helper()
	oneEventSettle(t, g)
	for _, id := range ids {
		if lastHostOn(g, id) {
			t.Errorf("%s: setup: one of the %d is still there", name, len(ids))
			return
		}
	}
	if got, want := seat.Life-before, len(ids)*len(ids); got != want {
		t.Errorf("%s: %d triggers, want %d", name, got, want)
	}
}

func TestEachSpellMovesItsPermanentsInOneEvent(t *testing.T) {
	for _, tc := range []struct {
		name string
		// The permanents, all seat 1's.
		kinds  []string
		params game.CastSpellParams
		// The spell names the first alone and finds the others itself.
		firstOnly bool
		// One target clause for each permanent, in order.
		clauses bool
	}{
		{name: "Dead Ringers", kinds: []string{oneEventCreature, oneEventCreature}},
		{name: "Finale of Eternity", kinds: []string{oneEventCreature, oneEventCreature, oneEventCreature}, params: game.CastSpellParams{XValue: 3}},
		{name: "Lavaball Trap", kinds: []string{oneEventLand, oneEventLand}},
		{name: "Heliod's Intervention", kinds: []string{oneEventArtifact, oneEventEnchantment}, params: game.CastSpellParams{XValue: 2, Modes: []int{0}}},
		{name: "Klauth's Will", kinds: []string{oneEventArtifact, oneEventEnchantment}, params: game.CastSpellParams{XValue: 2, Modes: []int{1}}},
		{name: "Pest Infestation", kinds: []string{oneEventArtifact, oneEventEnchantment}, params: game.CastSpellParams{XValue: 2}},
		{name: "Red Sun's Twilight", kinds: []string{oneEventArtifact, oneEventArtifact}, params: game.CastSpellParams{XValue: 2}},
		{name: "Convert to Slime", kinds: []string{oneEventArtifact, oneEventCreature, oneEventEnchantment}, clauses: true},
		{name: "Grip of Desolation", kinds: []string{oneEventCreature, oneEventLand}},
		{name: "Spiteful Blow", kinds: []string{oneEventCreature, oneEventLand}},
		{name: "Sylvan Reclamation", kinds: []string{oneEventArtifact, oneEventEnchantment}},
		{name: "Into the Core", kinds: []string{oneEventArtifact, oneEventArtifact}},
		{name: "Undo", kinds: []string{oneEventCreature, oneEventCreature}},
		{name: "Counterintelligence", kinds: []string{oneEventCreature, oneEventCreature}},
		{name: "Blow Your House Down", kinds: []string{oneEventWall, oneEventWall, oneEventWall}},
		{name: "Wake of Destruction", kinds: []string{oneEventLand, oneEventLand}, firstOnly: true},
		{name: "Legions to Ashes", kinds: []string{oneEventCreature, oneEventCreature}, firstOnly: true},
		{name: "Echoing Ruin", kinds: []string{oneEventArtifact, oneEventArtifact}, firstOnly: true},
		{name: "Sever the Bloodline", kinds: []string{oneEventCreature, oneEventCreature}, firstOnly: true},
	} {
		g := effectstest.NewCatalogGame(t)
		opp := g.Seats[1]
		var ids []uuid.UUID
		for _, k := range tc.kinds {
			ids = append(ids, oneEventWatcher(t, g, opp, game.Card{TypeLine: k}))
		}
		params := tc.params
		params.Targets = effectstest.CardRefs(ids...)
		if tc.firstOnly {
			params.Targets = params.Targets[:1]
		}
		if tc.clauses {
			for i := range params.Targets {
				params.Targets[i].Slot = i
			}
		}
		effectstest.CastFromHand(t, g, game.Card{Name: tc.name, TypeLine: "Sorcery", OracleID: lastHostOracle(t, tc.name)}, params)
		oneEventCheck(t, g, tc.name, opp, opp.Life, ids)
	}
}

// "Destroy all Equipment attached to that creature", which are two tokens.
func TestAttachedEquipmentIsDestroyedInOneEvent(t *testing.T) {
	for _, name := range []string{"Turn to Slag", "Fires of Mount Doom"} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		tank := effectstest.B12Creature(g, opp.ID, "Tank", "Creature — Bear", 6, 9)
		var ids []uuid.UUID
		for range 2 {
			id := oneEventWatcher(t, g, opp, game.Card{TypeLine: oneEventEquipment})
			effectstest.AttachForTest(t, g, id, tank)
			ids = append(ids, id)
		}
		life := opp.Life
		if name == "Turn to Slag" {
			effectstest.CastCatalogSpell(t, g, name, "Sorcery", lastHostOracle(t, name), effectstest.CardRefs(tank))
		} else {
			effectstest.CastCatalogSpell(t, g, name, "Legendary Enchantment", lastHostOracle(t, name), nil)
			effectstest.B04WaitForPick(t, g, me.ID)
			effectstest.PickCard(t, g, me.ID, tank)
		}
		oneEventCheck(t, g, name, opp, life, ids)
	}
}

// Enters triggers with several targets.
func TestEntersTriggersMoveTheirTargetsInOneEvent(t *testing.T) {
	for _, tc := range []struct {
		name, typeLine string
		kinds          []string
		// "You may": it asks as it resolves.
		may bool
	}{
		{"Terastodon", "Creature — Elephant", []string{oneEventArtifact, oneEventEnchantment, oneEventLand}, false},
		{"Angel of Serenity", "Creature — Angel", []string{oneEventCreature, oneEventCreature}, true},
		// X is the Vampires its controller controls: itself and the one there.
		{"Midnight Arsonist", "Creature — Vampire", []string{oneEventArtifact, oneEventArtifact}, false},
	} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.B12Creature(g, me.ID, "Vampire", "Creature — Vampire", 1, 1)
		var ids []uuid.UUID
		for _, k := range tc.kinds {
			ids = append(ids, oneEventWatcher(t, g, opp, game.Card{TypeLine: k}))
		}
		life := opp.Life
		effectstest.CastFromHand(t, g, game.Card{Name: tc.name, TypeLine: tc.typeLine, OracleID: lastHostOracle(t, tc.name), Power: 5, Toughness: 6}, game.CastSpellParams{})
		effectstest.B04WaitForPick(t, g, me.ID)
		effectstest.AnswerTriggerTargets(t, g, me.ID, ids...)
		if tc.may {
			effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
		}
		oneEventCheck(t, g, tc.name, opp, life, ids)
	}
}

// Sweep: "return any number of Mountains you control to their owner's hand".
func TestSweepReturnsItsLandsInOneEvent(t *testing.T) {
	const name = "Barrel Down Sokenzan"
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	big := effectstest.B12Creature(g, opp.ID, "Big", "Creature — Ogre", 5, 9)
	ids := []uuid.UUID{
		oneEventWatcher(t, g, me, game.Card{TypeLine: "Token Land — Mountain"}),
		oneEventWatcher(t, g, me, game.Card{TypeLine: "Token Land — Mountain"}),
	}
	effectstest.CastCatalogSpell(t, g, name, "Instant — Arcane", lastHostOracle(t, name), effectstest.CardRefs(big))
	effectstest.PassPriorityAroundTable(t, g)
	life := me.Life
	effectstest.AnswerChooseCards(t, g, me.ID, ids...)
	oneEventCheck(t, g, name, me, life, ids)
}

// Separate instructions are followed in order (CR 608.2c), so the second
// permanent is still there as the first leaves: the first sees one go and the
// second sees both, which is 3 triggers and not 4.
func TestSeparateInstructionsDoNotShareAnEvent(t *testing.T) {
	const incident = "An Incident Has Occurred"
	for _, tc := range []struct {
		name   string
		kinds  []string
		params game.CastSpellParams
	}{
		{"Primitive Justice", []string{oneEventArtifact, oneEventArtifact}, game.CastSpellParams{OptionalCosts: []int{0}}},
		{"Return to Dust", []string{oneEventArtifact, oneEventEnchantment}, game.CastSpellParams{}},
		{incident, nil, game.CastSpellParams{}},
	} {
		g := effectstest.InMainPhase(t)
		opp := g.Seats[1]
		life := opp.Life
		var ids []uuid.UUID
		if tc.name == incident {
			ids = []uuid.UUID{
				oneEventWatcher(t, g, opp, game.Card{TypeLine: "Token Creature — Bird", Keywords: []string{"flying"}}),
				oneEventWatcher(t, g, opp, game.Card{TypeLine: "Token Artifact — Attraction"}),
			}
			effectstest.B02cCastModalSpell(t, g, incident, "Sorcery", lastHostOracle(t, incident), []int{0, 1},
				[]game.TargetRef{effectstest.P1g3ModeCard(ids[0], 0), effectstest.P1g3ModeCard(ids[1], 1)})
			effectstest.PassPriorityAroundTable(t, g)
			effectstest.AnswerMayChoice(t, g, g.Seats[0].ID, false) // no apology
		} else {
			for _, k := range tc.kinds {
				ids = append(ids, oneEventWatcher(t, g, opp, game.Card{TypeLine: k}))
			}
			params := tc.params
			params.Targets = effectstest.CardRefs(ids...)
			effectstest.CastFromHand(t, g, game.Card{Name: tc.name, TypeLine: "Sorcery", OracleID: lastHostOracle(t, tc.name)}, params)
		}
		oneEventSettle(t, g)
		if lastHostOn(g, ids[0]) || lastHostOn(g, ids[1]) {
			t.Errorf("%s: setup: something is still there", tc.name)
			continue
		}
		if got := opp.Life - life; got != 3 {
			t.Errorf("%s: %d triggers, want 3", tc.name, got)
		}
	}
}

func TestBlackHoleDestroysInOneEvent(t *testing.T) {
	const hole = "Black Hole"
	g := effectstest.InMainPhase(t)
	opp := g.Seats[1]
	effectstest.PushAttraction(g, g.Seats[0].ID, "Filler", "", effectstest.EveryNumber...)
	effectstest.RollToVisit(t, g, g.Seats[0].ID)
	effectstest.FrSettle(t, g)
	ids := []uuid.UUID{
		oneEventWatcher(t, g, opp, game.Card{TypeLine: oneEventCreature}),
		oneEventWatcher(t, g, opp, game.Card{TypeLine: oneEventCreature}),
	}
	refs := effectstest.CardRefs(ids...)
	refs[1].Slot = 1
	effectstest.CastCatalogSpell(t, g, hole, "Sorcery", lastHostOracle(t, hole), refs)
	oneEventCheck(t, g, hole, opp, opp.Life, ids)
}

// "At the beginning of your upkeep, exile this artifact, all creatures …".
func TestSphereOfAnnihilationExilesInOneEvent(t *testing.T) {
	const name = "Sphere of Annihilation"
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.Batch01AdvanceToStepOf(t, g, 1, game.StepUpkeep)
	sphere := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: name, TypeLine: "Artifact", OracleID: lastHostOracle(t, name), Counters: map[string]int{"void": 1}})
	ids := []uuid.UUID{
		oneEventWatcher(t, g, opp, game.Card{TypeLine: oneEventCreature}),
		oneEventWatcher(t, g, opp, game.Card{TypeLine: oneEventCreature}),
	}
	effectstest.Batch01AdvanceToStepOf(t, g, 0, game.StepUpkeep)
	oneEventCheck(t, g, name, opp, opp.Life, ids)
	if lastHostOn(g, sphere) {
		t.Error("the Sphere is still there")
	}
}

// "Whenever chaos ensues, destroy target creature and all other creatures with
// the same name as that creature."
func TestIsleOfVesuvaDestroysInOneEvent(t *testing.T) {
	const name = "Isle of Vesuva"
	g, _ := effectstest.NewPlaneGame(t, effectstest.PlaneFixture{Oracle: lastHostOracle(t, name), Name: name, TypeLine: "Plane — Dominaria"})
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[0], g.Seats[1]
	ids := []uuid.UUID{
		oneEventWatcher(t, g, opp, game.Card{TypeLine: oneEventCreature}),
		oneEventWatcher(t, g, opp, game.Card{TypeLine: oneEventCreature}),
	}
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventRollDie, Actor: me.ID, Sides: 6, PlanarFace: game.PlanarFaceChaos})
	})
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTarget(t, g, ids[0])
	oneEventCheck(t, g, name, opp, opp.Life, ids)
}
