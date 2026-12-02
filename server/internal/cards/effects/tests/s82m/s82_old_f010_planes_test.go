package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f010_planes_test.go — Planechase Anthology planes, gap7 batch f010 (#6479, S82).

var (
	f010Takenuma  = effectstest.PlaneFixture{Oracle: "de53c948-b371-4f79-a965-33c44d0b44de", Name: "Takenuma", TypeLine: "Plane — Kamigawa"}
	f010Tazeem    = effectstest.PlaneFixture{Oracle: "97f708de-9271-4137-a9fe-dda25b922900", Name: "Tazeem", TypeLine: "Plane — Zendikar"}
	f010Tember    = effectstest.PlaneFixture{Oracle: "bbb1d13c-a3ce-4151-883a-cce9bbd584d0", Name: "Tember City", TypeLine: "Plane — Kinshala"}
	f010Barony    = effectstest.PlaneFixture{Oracle: "5503c308-560d-4d5f-a86a-4b06d9947ddc", Name: "The Dark Barony", TypeLine: "Plane — Ulgrotha"}
	f010Fog       = effectstest.PlaneFixture{Oracle: "a04d05ed-1b9b-4407-8780-c75c102a94dd", Name: "The Eon Fog", TypeLine: "Plane — Equilor"}
	f010Sphere    = effectstest.PlaneFixture{Oracle: "13e801cd-e537-4ea6-8c3d-21b142bdc026", Name: "The Fourth Sphere", TypeLine: "Plane — Phyrexia"}
	f010Hippo     = effectstest.PlaneFixture{Oracle: "cde8d8c4-5e2b-452f-b3e9-bb9f2e745ec9", Name: "The Hippodrome", TypeLine: "Plane — Segovia"}
	f010Maelstrom = effectstest.PlaneFixture{Oracle: "e28deac5-d3c4-48e9-974c-093e3122f317", Name: "The Maelstrom", TypeLine: "Plane — Alara"}
	f010Maze      = effectstest.PlaneFixture{Oracle: "2d84be6d-49a5-4200-8cd3-d8653dfd0899", Name: "The Zephyr Maze", TypeLine: "Plane — Kyneth"}
)

func f010Chaos(t *testing.T, g *game.Game, roller uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventRollDie, Actor: roller, Sides: 6, PlanarFace: game.PlanarFaceChaos})
	})
	g.RunStateChecksForTest()
}

func f010Registered(t *testing.T, planes ...effectstest.PlaneFixture) {
	t.Helper()
	for _, p := range planes {
		spec, ok := effects.Lookup(p.Oracle)
		if !ok {
			t.Errorf("%s is not registered", p.Name)
			continue
		}
		if spec.Name != p.Name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", p.Name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func f010Land(g *game.Game, owner uuid.UUID) uuid.UUID {
	return effectstest.PushLandFor(g, owner, "Island", "Basic Land — Island")
}

func TestF010AllRegisteredFull(t *testing.T) {
	f010Registered(t, f010Takenuma, f010Tazeem, f010Tember, f010Barony, f010Fog, f010Sphere, f010Hippo, f010Maelstrom, f010Maze)
}

func TestF010TazeemStopsBlockingAndChaosDrawsPerLand(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f010Tazeem)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	atk := effectstest.PushVanillaCreature(g, me.ID, "Attacker", 2, 2)
	blk := effectstest.PushVanillaCreature(g, opp.ID, "Blocker", 2, 2)
	g.BumpLayerVersionForTest()
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if _, err := g.DeclareAttackers([]game.AttackDeclaration{{Attacker: atk, Target: opp.ID}}); err != nil {
		t.Fatalf("DeclareAttackers: %v", err)
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlockers([]game.BlockDeclaration{{Blocker: blk, Attacker: atk}}); err == nil {
		t.Error("a creature blocked while Tazeem was face up")
	}

	g2, _ := effectstest.NewPlaneGame(t, f010Tazeem)
	effectstest.AdvanceToMain(t, g2)
	me2 := g2.Seats[g2.Turn.ActiveSeat]
	for range 3 {
		f010Land(g2, me2.ID)
	}
	before := len(me2.Hand.Cards)
	f010Chaos(t, g2, me2.ID)
	effectstest.PassPriorityAroundTable(t, g2)
	if got := len(me2.Hand.Cards) - before; got != 3 {
		t.Errorf("drew %d cards, want 3", got)
	}
}

func TestF010TemberCityDamagesWhoTapsALandAndChaosIsAnEdict(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f010Tember)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	land := f010Land(g, me.ID)
	life := me.Life
	effectstest.TapForMana(t, g, me.ID, land)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life-1 {
		t.Errorf("life %d after tapping a land, want %d", me.Life, life-1)
	}
	oppLand := f010Land(g, opp.ID)
	oppLife := opp.Life
	effectstest.TapForMana(t, g, opp.ID, oppLand)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != oppLife-1 {
		t.Errorf("an opponent's life %d after tapping a land, want %d", opp.Life, oppLife-1)
	}
}

func TestF010TemberCityChaosMakesEachOtherPlayerSacrificeANonland(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f010Tember)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	mine := effectstest.PushVanillaCreature(g, me.ID, "Mine", 1, 1)
	theirs := map[uuid.UUID]uuid.UUID{}
	for _, s := range g.Seats {
		if s.ID != me.ID {
			f010Land(g, s.ID)
			theirs[s.ID] = effectstest.PushVanillaCreature(g, s.ID, "Theirs", 1, 1)
		}
	}
	f010Chaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	for _, s := range g.Seats {
		if s.ID != me.ID {
			effectstest.AnswerSacrifice(t, g, s.ID, theirs[s.ID])
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := effectstest.BattlefieldCard(g, mine); !ok {
		t.Error("the planar controller sacrificed a permanent")
	}
	for _, id := range theirs {
		if _, ok := effectstest.BattlefieldCard(g, id); ok {
			t.Error("another player kept their nonland permanent")
		}
	}
}

func TestF010ZephyrMazeShiftsPowerByFlying(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f010Maze)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	flyer := effectstest.PushVanillaCreature(g, me.ID, "Flyer", 2, 2)
	walker := effectstest.PushVanillaCreature(g, me.ID, "Walker", 3, 3)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == flyer {
				g.Battlefield.Cards[i].Keywords = append(g.Battlefield.Cards[i].Keywords, "flying")
			}
		}
	})
	g.BumpLayerVersionForTest()
	if p, _ := effectstest.MkmMPPT(t, g, flyer); p != 4 {
		t.Errorf("flyer power %d, want 4", p)
	}
	if p, _ := effectstest.MkmMPPT(t, g, walker); p != 1 {
		t.Errorf("walker power %d, want 1", p)
	}
	f010Chaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTarget(t, g, walker)
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := effectstest.MkmMPPT(t, g, walker); p != 5 {
		t.Errorf("walker power %d after gaining flying, want 5", p)
	}
}

func TestF010EonFogSkipsUntapAndChaosUntapsEverything(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f010Fog)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == bear {
				g.Battlefield.Cards[i].Tapped = true
			}
		}
	})
	f010Chaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.TappedOnBattlefield(t, g, bear) {
		t.Error("chaos did not untap the creature")
	}
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == bear {
				g.Battlefield.Cards[i].Tapped = true
			}
		}
	})
	for range len(g.Seats) {
		effectstest.ToNextUpkeep(t, g)
	}
	if !effectstest.TappedOnBattlefield(t, g, bear) {
		t.Error("the creature untapped during an untap step the plane should have skipped")
	}
}

func TestF010HippodromeShrinksPowerAndChaosMayDestroyAZeroPowerCreature(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f010Hippo)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	small := effectstest.PushVanillaCreature(g, me.ID, "Small", 5, 5)
	big := effectstest.PushVanillaCreature(g, me.ID, "Big", 7, 7)
	g.BumpLayerVersionForTest()
	if p, _ := effectstest.MkmMPPT(t, g, small); p != 0 {
		t.Fatalf("small power %d, want 0", p)
	}
	f010Chaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTarget(t, g, big)
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := effectstest.BattlefieldCard(g, big); !ok {
		t.Error("a creature with power above 0 was destroyed")
	}
	f010Chaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTarget(t, g, small)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerMayChoice(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := effectstest.BattlefieldCard(g, small); ok {
		t.Error("the zero-power creature was not destroyed")
	}
}

func TestF010FourthSphereSacrificesNonblackAndChaosMakesAZombie(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f010Sphere)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	f010Chaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if n, _ := effectstest.CountTokensNamed(g, me.ID, "Zombie"); n != 1 {
		t.Errorf("%d Zombies after chaos, want 1", n)
	}
	next := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	green := effectstest.PushVanillaCreature(g, next.ID, "Green Bear", 2, 2)
	black := effectstest.PushVanillaCreature(g, next.ID, "Black Bear", 2, 2)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == black {
				g.Battlefield.Cards[i].Colors = []string{"B"}
			}
			if g.Battlefield.Cards[i].InstanceID == green {
				g.Battlefield.Cards[i].Colors = []string{"G"}
			}
		}
	})
	g.BumpLayerVersionForTest()
	effectstest.ToNextUpkeep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, next.ID, green)
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := effectstest.BattlefieldCard(g, green); ok {
		t.Error("the nonblack creature was not sacrificed")
	}
	if _, ok := effectstest.BattlefieldCard(g, black); !ok {
		t.Error("the black creature was sacrificed")
	}
}

func TestF010TakenumaDrawsForTheControllerOfADepartingCreatureAndChaosBounces(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f010Takenuma)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	theirs := effectstest.PushVanillaCreature(g, opp.ID, "Theirs", 1, 1)
	before := len(opp.Hand.Cards)
	g.WithWriteLock(func() {
		if err := g.SacrificePermanentForEffect(theirs); err != nil {
			t.Fatalf("sacrifice: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	if got := len(opp.Hand.Cards) - before; got != 1 {
		t.Errorf("the departed creature's controller drew %d, want 1", got)
	}
	mine := effectstest.PushVanillaCreature(g, me.ID, "Mine", 2, 2)
	handBefore := len(me.Hand.Cards)
	f010Chaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTarget(t, g, mine)
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := effectstest.BattlefieldCard(g, mine); ok {
		t.Error("the creature was not returned to hand")
	}
	// The bounced creature left the battlefield too, so its controller drew.
	if got := len(me.Hand.Cards) - handBefore; got != 2 {
		t.Errorf("the planar controller's hand grew by %d, want 2 (the creature and a card)", got)
	}
}

func TestF010DarkBaronyDrainsForNonblackCardsAndChaosDiscards(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f010Barony)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	life := opp.Life
	effectstest.PushGraveyardCardWithTypeLineID(opp, "Dead Sorcery", "Sorcery")
	g.WithWriteLock(func() {
		for i := range opp.Hand.Cards {
			opp.Hand.Cards[i].Colors = []string{"G"}
		}
		c, _ := opp.Hand.Top()
		if err := g.DiscardCardsKeyedForEffect(opp.ID, []uuid.UUID{c.InstanceID}, uuid.Nil, game.KeyedTail{}); err != nil {
			t.Fatalf("discard: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-1 {
		t.Errorf("life %d after a nonblack card was discarded, want %d", opp.Life, life-1)
	}
	f010Chaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	for _, s := range g.Seats {
		if s.ID != me.ID {
			effectstest.DiscardFromHand(t, g, s.ID)
		}
	}
}

func f010Walk(t *testing.T, g *game.Game, oracle string) {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat].ID
	g.WithWriteLock(func() {
		if _, ok := effectstest.FaceUpPlane(g, oracle); ok {
			if err := g.PlaneswalkForEffect(me); err != nil {
				t.Fatalf("PlaneswalkForEffect: %v", err)
			}
		}
		c, err := g.PlanarDeck.Remove(effectstest.PlaneID(g, oracle))
		if err != nil {
			t.Fatalf("plane %s is not in the planar deck: %v", oracle, err)
		}
		g.PlanarDeck.PushTop(c)
		if err := g.PlaneswalkForEffect(me); err != nil {
			t.Fatalf("PlaneswalkForEffect: %v", err)
		}
	})
	if _, ok := effectstest.FaceUpPlane(g, oracle); !ok {
		t.Fatalf("plane %s is not face up after the planeswalk", oracle)
	}
}

func TestF010MaelstromPutsARevealedPermanentOntoTheBattlefield(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f010Maelstrom)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	top := effectstest.PushLibraryTyped(me, "Top Bear", "Creature — Bear")
	g.WithWriteLock(func() {
		for i := range me.Library.Cards {
			if me.Library.Cards[i].InstanceID == top {
				me.Library.Cards[i].Power, me.Library.Cards[i].Toughness = 2, 2
			}
		}
	})
	// Walk away and back to the Maelstrom: "when you planeswalk to" it.
	f010Walk(t, g, f010Maelstrom.Oracle)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerMayChoice(t, g, me.ID, true)
	effectstest.AnswerChooseCards(t, g, me.ID, top)
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := effectstest.BattlefieldCard(g, top); !ok {
		t.Error("the revealed permanent card was not put onto the battlefield")
	}
}

func TestF010MaelstromPutsAnUnplayedRevealedCardOnTheBottom(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f010Maelstrom)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	top := effectstest.PushLibraryTyped(me, "Top Spell", "Sorcery")
	f010Walk(t, g, f010Maelstrom.Oracle)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerMayChoice(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Library.Cards[0].InstanceID; got != top {
		t.Errorf("the revealed nonpermanent card is not on the bottom of the library")
	}
}

func TestF010MaelstromChaosReturnsAPermanentCardFromTheGraveyard(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f010Maelstrom)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.PushGraveyardCardWithTypeLineID(me, "Dead Bear", "Creature — Bear")
	spell := effectstest.PushGraveyardCardWithTypeLineID(me, "Dead Spell", "Sorcery")
	_ = spell
	f010Chaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTarget(t, g, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := effectstest.BattlefieldCard(g, bear); !ok {
		t.Error("the permanent card was not returned to the battlefield")
	}
}
