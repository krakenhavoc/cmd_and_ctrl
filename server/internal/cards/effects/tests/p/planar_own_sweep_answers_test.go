package testsp

import (
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// planar_own_sweep_answers_test.go is #8155. The planar controller
// controls every planar trigger, so the roller's own chaos sweep (Astral
// Arena's 2 damage to each creature) or encounter (Planewide Disaster) is
// the roller's own trigger, and it takes the roller's creatures too. The
// answer window built its matches from opponents' items only, so under it
// Selfless Spirit carried answers_now false, the #323 carve-out passed the
// all-own stack, and smart auto-pass passed the roller through their own
// wipe. #7434 already keeps every verdict under such a trigger, "a save is
// a play it would lose"; now the trigger also matches the saving kinds.

// ownVerdicts rolls chaos for the active player with plane face up, with
// the roller holding a Selfless Spirit, a protect relic and a 2/2 bear,
// and returns the roller's verdicts while they hold priority over their
// own chaos trigger.
func ownChaosVerdicts(t *testing.T, plane effectstest.PlaneFixture) (spirit, protect *bool) {
	t.Helper()
	g, _ := effectstest.NewPlaneGame(t, plane)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.B12Creature(g, opp.ID, "Other Bear", "Creature — Bear", 2, 2)
	sp := effectstest.PushCatalogPermanent(g, me.ID, "Selfless Spirit", "Creature — Spirit", oracleSelflessSpirit8082, false)
	relic := ownSweepRelic(g, me.ID, game.AnswerProtect)
	rollChaos(t, g, me.ID)
	if len(g.StackMeta) != 1 {
		t.Fatalf("%d items on the stack, want the chaos trigger", len(g.StackMeta))
	}
	if g.Seats[g.Turn.PriorityHolder].ID != me.ID {
		t.Fatalf("priority with seat %d, want the roller", g.Turn.PriorityHolder)
	}
	for _, m := range legal.EnumerateFor(g, me.ID) {
		switch {
		case m.Source == sp && m.Kind == legal.KindActivate:
			spirit = m.AnswersNow
		case m.Source == relic && m.Kind == legal.KindActivate:
			protect = m.AnswersNow
		}
	}
	return spirit, protect
}

func TestYourOwnAstralArenaChaosStopsYouForSelflessSpirit(t *testing.T) {
	spirit, protect := ownChaosVerdicts(t, PlaneAstralArena)
	if !ownSweepTrue(spirit) {
		t.Errorf("Selfless Spirit under your own Astral Arena chaos: answers_now %s, want true", ownSweepVerdict(spirit))
	}
	if !ownSweepTrue(protect) {
		t.Errorf("protect under your own Astral Arena chaos: answers_now %s, want true", ownSweepVerdict(protect))
	}
}

// #7704's reading holds for your own trigger too: indestructible saves
// nothing from Grand Ossuary's exile, a phase-out does.
func TestYourOwnGrandOssuaryChaosStopsYouForProtectNotSurvive(t *testing.T) {
	spirit, protect := ownChaosVerdicts(t, PlaneGrandOssuary)
	if ownSweepTrue(spirit) {
		t.Error("Selfless Spirit under your own Grand Ossuary exile: answers_now true, want false")
	}
	if !ownSweepTrue(protect) {
		t.Errorf("protect under your own Grand Ossuary exile: answers_now %s, want true", ownSweepVerdict(protect))
	}
}

// Prime Minister's Cabinet Room's vote exiles only creatures its
// controller doesn't control (Sweep.OpponentsOnly): nothing of yours.
func TestYourOwnCabinetRoomVoteDoesNotStopYou(t *testing.T) {
	spirit, protect := ownChaosVerdicts(t, d103Cabinet)
	if ownSweepTrue(spirit) || ownSweepTrue(protect) {
		t.Errorf("your own Cabinet Room vote: Spirit %s, protect %s, want neither true", ownSweepVerdict(spirit), ownSweepVerdict(protect))
	}
}

// Planewide Disaster's encounter is the planeswalker's own trigger: it
// destroys their creatures as well.
func TestYourOwnPlanewideDisasterStopsYouForSelflessSpirit(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, phPlanewide)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat].ID
	effectstest.B12Creature(g, me, "Bear", "Creature — Bear", 2, 2)
	sp := effectstest.PushCatalogPermanent(g, me, "Selfless Spirit", "Creature — Spirit", oracleSelflessSpirit8082, false)
	planeswalkToPlane(t, g, phPlanewide.Oracle)
	g.RunStateChecksForTest()
	if g.Seats[g.Turn.PriorityHolder].ID != me {
		t.Fatalf("priority with seat %d, want the planeswalker", g.Turn.PriorityHolder)
	}
	var got *bool
	for _, m := range legal.EnumerateFor(g, me) {
		if m.Source == sp && m.Kind == legal.KindActivate {
			got = m.AnswersNow
		}
	}
	if !ownSweepTrue(got) {
		t.Errorf("Selfless Spirit under your own Planewide Disaster: answers_now %s, want true", ownSweepVerdict(got))
	}
}

// A trigger of yours that sweeps nothing of yours still passes: the
// bear-free seat under its own Astral Arena chaos has nothing to save.
func TestYourOwnSweepWithNothingOfYoursDoesNotStopYou(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneAstralArena)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat].ID
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)].ID
	effectstest.B12Creature(g, opp, "Other Bear", "Creature — Bear", 2, 2)
	relic := ownSweepRelic(g, me, game.AnswerProtect)
	rollChaos(t, g, me)
	for _, m := range legal.EnumerateFor(g, me) {
		if m.Source == relic && m.Kind == legal.KindActivate && ownSweepTrue(m.AnswersNow) {
			t.Error("protect under your own Astral Arena chaos with no creature of yours: answers_now true, want false")
		}
	}
}

var (
	planeFourthSphere8155 = effectstest.PlaneFixture{Oracle: "13e801cd-e537-4ea6-8c3d-21b142bdc026", Name: "The Fourth Sphere", TypeLine: "Plane — Phyrexia"}
	planeDiningCar8155    = effectstest.PlaneFixture{Oracle: "7099883d-0a4b-47ae-bff8-a96efa7a3a9a", Name: "The Dining Car", TypeLine: "Plane — Spacecraft"}
	planeAshenIdol8155    = effectstest.PlaneFixture{Oracle: "ac4fe2a2-76ff-49d9-b506-26a17b4bf892", Name: "Lair of the Ashen Idol", TypeLine: "Plane — Azgol"}
)

// An upkeep edict on the planar controller ("at the beginning of your
// upkeep, sacrifice a creature") is their own trigger in their own upkeep.
// It declares the edict and whose it is (EdictEventActor), so a save
// matches for them and for nobody else.
func TestYourOwnPlanarUpkeepEdictStopsOnlyYou(t *testing.T) {
	for _, fx := range []effectstest.PlaneFixture{planeFourthSphere8155, planeDiningCar8155, planeAshenIdol8155} {
		t.Run(fx.Name, func(t *testing.T) {
			g, _ := effectstest.NewPlaneGame(t, fx)
			first := g.Turn.ActiveSeat
			upkeepOf := g.Seats[(first+1)%len(g.Seats)]
			after := g.Seats[(first+2)%len(g.Seats)]
			own := ownSweepRelics(g, upkeepOf.ID)
			other := ownSweepRelics(g, after.ID)
			for i := 0; !(g.Turn.ActiveSeat != first && g.Turn.Step == game.StepUpkeep && len(g.StackMeta) > 0); i++ {
				if i > 40 {
					t.Fatalf("never reached the next upkeep with the plane's trigger (step %v, %d items)", g.Turn.Step, len(g.StackMeta))
				}
				if len(g.StackMeta) > 0 {
					effectstest.PassPriorityAroundTable(t, g)
					continue
				}
				if _, err := g.AdvanceStep(); err != nil {
					t.Fatal(err)
				}
				g.RunStateChecksForTest()
			}
			if g.Seats[g.Turn.ActiveSeat] != upkeepOf || g.Seats[g.Turn.PriorityHolder] != upkeepOf {
				t.Fatalf("priority with seat %d in seat %d's upkeep, want the next seat in its own", g.Turn.PriorityHolder, g.Turn.ActiveSeat)
			}
			mine := ownSweepVerdicts(t, g, upkeepOf.ID, own)
			for _, a := range []game.Answers{game.AnswerProtect, game.AnswerSacOutlet} {
				if !ownSweepTrue(mine[a]) {
					t.Errorf("%s under your own %s edict in your upkeep: answers_now %s, want true", a, fx.Name, ownSweepVerdict(mine[a]))
				}
			}
			if err := g.PassPriority(); err != nil {
				t.Fatal(err)
			}
			for a, v := range ownSweepVerdicts(t, g, after.ID, other) {
				if ownSweepTrue(v) {
					t.Errorf("%s for another player under %s's edict: answers_now true, want false", a, fx.Name)
				}
			}
		})
	}
}

// ownSweepRelic is a permanent whose one free activation declares `a`
// and nothing else, so its verdict is the window's match for `a`.
func ownSweepRelic(g *game.Game, owner uuid.UUID, a game.Answers) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Relic (" + a.String() + ")", TypeLine: "Artifact",
		Owner: owner, Controller: owner,
		ActivatedAbilities: []game.ActivatedAbilityShape{{
			Label:   "Answer: " + a.String(),
			Purpose: game.Purpose{Answers: a},
			Effect:  func(*game.Game, *game.StackItem) error { return nil },
		}},
	})
}

// ownSweepRelics puts a protect, a survive and a sac_outlet relic and a
// 2/2 under `seat`.
func ownSweepRelics(g *game.Game, seat uuid.UUID) map[game.Answers]uuid.UUID {
	effectstest.B12Creature(g, seat, "Bear", "Creature — Bear", 2, 2)
	out := map[game.Answers]uuid.UUID{}
	for _, a := range []game.Answers{game.AnswerProtect, game.AnswerSurvive, game.AnswerSacOutlet} {
		out[a] = ownSweepRelic(g, seat, a)
	}
	return out
}

// ownSweepVerdicts is each relic's answers_now for `seat`.
func ownSweepVerdicts(t *testing.T, g *game.Game, seat uuid.UUID, relics map[game.Answers]uuid.UUID) map[game.Answers]*bool {
	t.Helper()
	out := map[game.Answers]*bool{}
	moves := legal.EnumerateFor(g, seat)
	for a, id := range relics {
		found := false
		for _, m := range moves {
			if m.Source == id && m.Kind == legal.KindActivate {
				out[a], found = m.AnswersNow, true
			}
		}
		if !found {
			t.Fatalf("%s's relic offers no activation", a)
		}
	}
	return out
}

func ownSweepTrue(v *bool) bool { return v != nil && *v }

func ownSweepVerdict(v *bool) string {
	if v == nil {
		return "none"
	}
	return fmt.Sprint(*v)
}
