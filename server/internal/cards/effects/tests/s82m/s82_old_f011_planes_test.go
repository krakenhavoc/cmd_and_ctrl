package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f011_planes_test.go — planes, gap7 batch f011 (#6479, S82).

var (
	f011Velis   = effectstest.PlaneFixture{Oracle: "1c4e174e-19fb-4c0a-b762-ef6d927392c9", Name: "Velis Vel", TypeLine: "Plane — Lorwyn"}
	f011Trail   = effectstest.PlaneFixture{Oracle: "b2c95c7a-a04c-46ef-a879-6eb08e444093", Name: "Trail of the Mage-Rings", TypeLine: "Plane — Vryn"}
	f011Kitchen = effectstest.PlaneFixture{Oracle: "1d2bad25-dbe3-4b51-a78b-4a95dd5669fe", Name: "Asmoranomardicadaistinaculdacar's Kitchen", TypeLine: "Plane — Hell"}
)

func f011Chaos(t *testing.T, g *game.Game, roller uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventRollDie, Actor: roller, Sides: 6, PlanarFace: game.PlanarFaceChaos})
	})
	g.RunStateChecksForTest()
}

func f011Walk(t *testing.T, g *game.Game, oracle string) {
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
}

func TestF011AllRegisteredFull(t *testing.T) {
	for _, p := range []effectstest.PlaneFixture{f011Velis, f011Trail, f011Kitchen} {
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

func TestF011VelisVelCountsSharedTypesAndChaosGrantsAllTypes(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f011Velis)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	shaman := effectstest.B12Creature(g, me.ID, "Elemental Shaman A", "Creature — Elemental Shaman", 1, 1)
	shaman2 := effectstest.B12Creature(g, opp.ID, "Elemental Shaman B", "Creature — Elemental Shaman", 1, 1)
	spirit := effectstest.B12Creature(g, me.ID, "Elemental Spirit", "Creature — Elemental Spirit", 1, 1)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	g.BumpLayerVersionForTest()
	for id, want := range map[uuid.UUID]int{shaman: 3, shaman2: 3, spirit: 3, bear: 2} {
		if p, _ := effectstest.MkmMPPT(t, g, id); p != want {
			t.Errorf("power %d, want %d", p, want)
		}
	}
	f011Chaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTarget(t, g, bear)
	effectstest.PassPriorityAroundTable(t, g)
	// The Bear now shares a type with all three Elementals (+3/+3), and each of
	// them has one more creature to share with.
	if p, _ := effectstest.MkmMPPT(t, g, bear); p != 5 {
		t.Errorf("the changeling Bear's power %d, want 5", p)
	}
	if p, _ := effectstest.MkmMPPT(t, g, spirit); p != 4 {
		t.Errorf("the Spirit's power %d, want 4", p)
	}
}

func TestF011TrailGivesEverySpellReboundAndChaosTutors(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f011Trail)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	seat := g.Turn.ActiveSeat
	opp := g.Seats[(seat+1)%len(g.Seats)]
	spell := effectstest.CastPlainSpell(t, g, me, "Sorcery")
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(spell) || effectstest.ReboundTriggersFor(g, spell) != 1 {
		t.Error("a sorcery cast from hand did not rebound")
	}
	g.WithWriteLock(func() { g.Turn.PriorityHolder = (seat + 1) % len(g.Seats) })
	theirs := effectstest.CastPlainSpell(t, g, opp, "Instant")
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(theirs) {
		t.Error("an opponent's instant cast from hand did not rebound")
	}
	target := effectstest.PushLibraryTyped(me, "Library Instant", "Instant")
	effectstest.PushLibraryTyped(me, "Library Bear", "Creature — Bear")
	f011Chaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerSearchByID(t, g, me.ID, target)
	effectstest.PassPriorityAroundTable(t, g)
	found := false
	for _, c := range me.Hand.Cards {
		if c.InstanceID == target {
			found = true
		}
	}
	if !found {
		t.Error("the instant card did not reach the hand")
	}
}

func TestF011KitchenMakesFoodDrainsOnLifeGainAndSacrificesForCards(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f011Kitchen)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	f011Walk(t, g, f011Kitchen.Oracle)
	effectstest.PassPriorityAroundTable(t, g)
	if n, _ := effectstest.CountTokensNamed(g, me.ID, "Food"); n != 1 {
		t.Fatalf("%d Food tokens after planeswalking here, want 1", n)
	}
	g.WithWriteLock(func() {
		if err := g.CreateTokenForEffect(me.ID, effects.TokenCard("1/1 white Soldier"), 1); err != nil {
			t.Fatalf("CreateTokenForEffect: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	if n, _ := effectstest.CountTokensNamed(g, me.ID, "Food"); n != 2 {
		t.Errorf("%d Food tokens after a creature entered, want 2", n)
	}
	life := opp.Life
	g.WithWriteLock(func() {
		if err := g.ChangePlayerLifeForEffect(uuid.Nil, me.ID, 3); err != nil {
			t.Fatalf("gain: %v", err)
		}
	})
	effectstest.AnswerPickTargetPlayer(t, g, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-3 {
		t.Errorf("opponent life %d, want %d", opp.Life, life-3)
	}
	other := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	hand, myLife := len(me.Hand.Cards), me.Life
	f011Chaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	var food []uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.Name == "Food" {
			food = append(food, c.InstanceID)
		}
	}
	prompt := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceOwnPermanents, me.ID)
	if prompt == nil {
		t.Fatal("no own-permanents prompt for the sacrifice")
	}
	if err := g.ResolveOwnPermanents(prompt.ID, me.ID, []uuid.UUID{other, food[0]}); err != nil {
		t.Fatalf("ResolveOwnPermanents: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := len(me.Hand.Cards) - hand; got != 2 {
		t.Errorf("drew %d cards, want 2", got)
	}
	if me.Life != myLife-2 {
		t.Errorf("life %d, want %d", me.Life, myLife-2)
	}
	if _, ok := effectstest.BattlefieldCard(g, other); ok {
		t.Error("the chosen creature was not sacrificed")
	}
}

var f011Lounge = effectstest.PlaneFixture{Oracle: "ddea0dcf-e8d1-44ea-9ce4-009fa8bbfb95", Name: "Black Lotus Lounge", TypeLine: "Plane — MagicCon"}

func TestF011BlackLotusLoungeMakesALotusAndChaosDrawsForArtifactTokens(t *testing.T) {
	spec, ok := effects.Lookup(f011Lounge.Oracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("Black Lotus Lounge is not registered Full: %+v", spec)
	}
	g, _ := effectstest.NewPlaneGame(t, f011Lounge)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	f011Walk(t, g, f011Lounge.Oracle)
	effectstest.PassPriorityAroundTable(t, g)
	var lotus uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Black Lotus" && c.Controller == me.ID && c.IsToken() && c.IsArtifact() {
			lotus = c.InstanceID
		}
	}
	if lotus == uuid.Nil {
		t.Fatal("no Black Lotus artifact token after planeswalking here")
	}
	effectstest.B28TapForMana(t, g, me.ID, lotus, "G")
	if got := len(effectstest.PoolColors(me)); got != 3 {
		t.Errorf("the Black Lotus made %d mana, want 3", got)
	}
	if _, ok := effectstest.BattlefieldCard(g, lotus); ok {
		t.Error("the Black Lotus was not sacrificed")
	}
	g.WithWriteLock(func() {
		if err := g.CreateTokenForEffect(opp.ID, effects.TreasureToken(), 2); err != nil {
			t.Fatalf("CreateTokenForEffect: %v", err)
		}
		if err := g.CreateTokenForEffect(me.ID, effects.TreasureToken(), 1); err != nil {
			t.Fatalf("CreateTokenForEffect: %v", err)
		}
	})
	myHand, oppHand := len(me.Hand.Cards), len(opp.Hand.Cards)
	f011Chaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if got := len(me.Hand.Cards) - myHand; got != 1 {
		t.Errorf("the planar controller drew %d, want 1", got)
	}
	if got := len(opp.Hand.Cards) - oppHand; got != 2 {
		t.Errorf("the opponent drew %d, want 2", got)
	}
}
