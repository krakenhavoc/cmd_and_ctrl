package testsm

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const magusOfTheUnseenOracle = "d8857977-c8a5-4703-9aaa-331b17c7a713"

func TestMagusOfTheUnseenIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(magusOfTheUnseenOracle)
	if !ok {
		t.Fatal("Magus of the Unseen is not registered")
	}
	if spec.Name != "Magus of the Unseen" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

type magusScene struct {
	g        *game.Game
	me, opp  *game.Player
	magus    uuid.UUID
	artifact uuid.UUID
}

func newMagusScene(t *testing.T) magusScene {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[0], g.Seats[1]
	s := magusScene{g: g, me: me, opp: opp}
	s.magus = effectstest.B12Push(g, me.ID, "Magus of the Unseen", "Creature — Human Wizard", magusOfTheUnseenOracle, 1, 1)
	s.artifact = effectstest.B12Push(g, opp.ID, "Their Rock", "Artifact", "", 0, 0)
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, s.artifact).Tapped = true })
	return s
}

func (s magusScene) steal(t *testing.T) {
	t.Helper()
	effectstest.FloatMana(t, s.g, s.me, "{C}{U}")
	effectstest.B16Activate(t, s.g, s.me.ID, s.magus, 0, game.ActivateAbilityParams{
		Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: s.artifact}},
	})
	effectstest.PassPriorityAroundTable(t, s.g)
	c, ok := effectstest.BattlefieldCard(s.g, s.artifact)
	if !ok || c.Controller != s.me.ID {
		t.Fatalf("the Magus's controller did not gain control (ok=%v)", ok)
	}
	if c.Tapped || !game.HasKeyword(&c, "haste") {
		t.Errorf("the stolen artifact is tapped=%v haste=%v, want untapped with haste", c.Tapped, game.HasKeyword(&c, "haste"))
	}
}

func magusWaiting(g *game.Game) int {
	n := 0
	g.ReadSnapshot(func() {
		for _, dt := range g.DelayedTriggers {
			if dt != nil && strings.HasPrefix(dt.Label, "Magus of the Unseen") {
				n++
			}
		}
	})
	return n
}

// CR 603.7: "When you lose control of the artifact, tap it" is a delayed
// trigger the resolution creates; the until-end-of-turn control ends in the
// cleanup step and the trigger taps the artifact, which is its owner's again.
func TestMagusOfTheUnseenTapsTheArtifactWhenControlEnds(t *testing.T) {
	s := newMagusScene(t)
	s.steal(t)
	effectstest.AdvanceToUpkeepOfSeat(t, s.g, 1)
	effectstest.PassPriorityAroundTable(t, s.g)
	c, ok := effectstest.BattlefieldCard(s.g, s.artifact)
	if !ok || c.Controller != s.opp.ID {
		t.Fatalf("control did not return (ok=%v)", ok)
	}
	if !c.Tapped {
		t.Error("the artifact was not tapped when its controller lost control")
	}
	if n := magusWaiting(s.g); n != 0 {
		t.Errorf("%d delayed triggers still waiting after firing (CR 603.7b: once)", n)
	}
}

// CR 603.7b: with no stated duration the trigger waits until it triggers, not
// until the turn ends. A second effect keeps the artifact under the Magus's
// controller past the cleanup step; the trigger is still waiting the next turn
// and fires when another player takes it.
func TestMagusOfTheUnseenWaitsUntilControlIsActuallyLost(t *testing.T) {
	s := newMagusScene(t)
	s.steal(t)
	s.g.WithWriteLock(func() {
		s.g.GainControlForEffect(s.magus, s.artifact, s.me.ID, game.IndefiniteDuration(), "test — keep it")
	})
	effectstest.AdvanceToUpkeepOfSeat(t, s.g, 1)
	effectstest.PassPriorityAroundTable(t, s.g)
	c, _ := effectstest.BattlefieldCard(s.g, s.artifact)
	if c.Controller != s.me.ID || c.Tapped {
		t.Fatalf("controller %v tapped %v, want still the Magus's controller's and untapped", c.Controller, c.Tapped)
	}
	if n := magusWaiting(s.g); n != 1 {
		t.Fatalf("%d delayed triggers waiting, want 1", n)
	}
	s.g.WithWriteLock(func() {
		s.g.GainControlForEffect(uuid.Nil, s.artifact, s.opp.ID, game.IndefiniteDuration(), "test — take it back")
	})
	s.g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, s.g)
	c, _ = effectstest.BattlefieldCard(s.g, s.artifact)
	if c.Controller != s.opp.ID || !c.Tapped {
		t.Errorf("controller %v tapped %v, want its owner's again and tapped", c.Controller, c.Tapped)
	}
	if n := magusWaiting(s.g); n != 0 {
		t.Errorf("%d delayed triggers still waiting", n)
	}
}

// Leaving the battlefield is losing control: the trigger fires and does
// nothing to the card, a new object (CR 400.7, 603.7c), and is gone.
func TestMagusOfTheUnseenArtifactThatLeavesIsNotWaitedOn(t *testing.T) {
	s := newMagusScene(t)
	s.steal(t)
	s.g.WithWriteLock(func() {
		if err := s.g.DestroyPermanentForEffect(s.artifact); err != nil {
			t.Fatal(err)
		}
	})
	s.g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, s.g)
	if n := magusWaiting(s.g); n != 0 {
		t.Errorf("%d delayed triggers still waiting on an artifact that left", n)
	}
}

func TestMagusOfTheUnseenRefusesAnArtifactYouControl(t *testing.T) {
	s := newMagusScene(t)
	mine := effectstest.B12Push(s.g, s.me.ID, "My Rock", "Artifact", "", 0, 0)
	effectstest.FloatMana(t, s.g, s.me, "{C}{U}")
	if err := s.g.ActivateCatalogAbility(s.me.ID, s.magus, 0, game.ActivateAbilityParams{
		Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: mine}},
	}); err == nil {
		t.Error("an artifact its controller controls was accepted")
	}
	creature := effectstest.B12Creature(s.g, s.opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	if err := s.g.ActivateCatalogAbility(s.me.ID, s.magus, 0, game.ActivateAbilityParams{
		Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: creature}},
	}); err == nil {
		t.Error("a nonartifact creature was accepted")
	}
}
