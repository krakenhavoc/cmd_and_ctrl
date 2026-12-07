package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Planechase Anthology plane cards, S82 gap8 batch g053 (S8-32, #6479).

var (
	PlaneSeaOfSand = effectstest.PlaneFixture{Oracle: "edd21d18-98d2-4e3f-8da1-1ba645b8f69c", Name: "Sea of Sand", TypeLine: "Plane — Rabiah"}
	PlaneSkybreen  = effectstest.PlaneFixture{Oracle: "61006acf-de38-420b-ab7a-685fbd64141c", Name: "Skybreen", TypeLine: "Plane — Kaldheim"}
)

// g053Draw puts a card of `typeLine` on top of p's library and draws it.
func g053Draw(t *testing.T, g *game.Game, p *game.Player, name, typeLine string) uuid.UUID {
	t.Helper()
	ids := effectstest.SetLibraryTopFirst(p, game.Card{Name: name, TypeLine: typeLine})
	if err := g.DrawCard(p.ID); err != nil {
		t.Fatalf("DrawCard: %v", err)
	}
	return ids[0]
}

func g053Revealed(g *game.Game, card uuid.UUID) bool {
	for _, ev := range g.Events {
		if ev.Kind == game.EventRevealCards && ev.CardID == card {
			return true
		}
	}
	return false
}

func TestSeaOfSandRevealsEveryDrawAndChangesTheDrawersLife(t *testing.T) {
	requirePlaneRegisteredFull(t, PlaneSeaOfSand)
	g, _ := effectstest.NewPlaneGame(t, PlaneSeaOfSand)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)

	myLife, oppLife := me.Life, opp.Life
	land := g053Draw(t, g, opp, "Island", "Basic Land — Island")
	effectstest.PassPriorityAroundTable(t, g)
	if !g053Revealed(g, land) {
		t.Error("an opponent's drawn land was not revealed")
	}
	if opp.Life != oppLife+3 || me.Life != myLife {
		t.Errorf("after a land draw: drawer %d (want %d), planar controller %d (want %d)", opp.Life, oppLife+3, me.Life, myLife)
	}

	spell := g053Draw(t, g, me, "Shock", "Instant")
	effectstest.PassPriorityAroundTable(t, g)
	if !g053Revealed(g, spell) {
		t.Error("the planar controller's drawn spell was not revealed")
	}
	if me.Life != myLife-3 || opp.Life != oppLife+3 {
		t.Errorf("after a nonland draw: drawer %d (want %d), other %d", me.Life, myLife-3, opp.Life)
	}

	// Planeswalked away, nothing is revealed and nothing triggers.
	g.WithWriteLock(func() { _ = g.PlaneswalkForEffect(me.ID) })
	effectstest.PassPriorityAroundTable(t, g)
	life := opp.Life
	after := g053Draw(t, g, opp, "Bear", "Creature — Bear")
	effectstest.PassPriorityAroundTable(t, g)
	if g053Revealed(g, after) || opp.Life != life {
		t.Errorf("Sea of Sand still worked after the planeswalk away (revealed=%v, life %d→%d)", g053Revealed(g, after), life, opp.Life)
	}
}

func TestSeaOfSandChaosPutsTargetPermanentOnTop(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneSeaOfSand)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	rollChaos(t, g, me.ID)
	effectstest.AnswerPickTargetIfOpen(t, g, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bear) {
		t.Fatal("the target is still on the battlefield")
	}
	if top, err := opp.Library.Top(); err != nil || top.InstanceID != bear {
		t.Errorf("the target is not on top of its owner's library")
	}
}

func TestSkybreenRevealsEveryLibraryTopAndBansSharedTypes(t *testing.T) {
	requirePlaneRegisteredFull(t, PlaneSkybreen)
	g, _ := effectstest.NewPlaneGame(t, PlaneSkybreen)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	g.WithWriteLock(func() {
		for _, p := range g.Seats {
			p.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest", Owner: p.ID, Controller: p.ID})
		}
		opp.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Opt", TypeLine: "Instant", Owner: opp.ID, Controller: opp.ID})
	})
	for _, p := range g.Seats {
		if v := g.LibraryTopVisibilityForEffect(p.ID); v != game.LibraryTopRevealed {
			t.Errorf("seat %s's library top visibility %v, want revealed", p.Name, v)
		}
	}
	// An opponent's library shows an instant: the planar controller's instant
	// is refused, a sorcery is not.
	if _, err := effectstest.CastFromHandErr(g, me, "Shock", "Instant", "", "", game.CastSpellParams{}); err == nil {
		t.Error("an instant was cast while an instant is on top of a library")
	}
	if _, err := effectstest.CastFromHandErr(g, me, "Ponder", "Sorcery", "", "", game.CastSpellParams{}); err != nil {
		t.Errorf("a sorcery was refused: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	// A Kindred card shares only one of its types to be refused: an artifact
	// creature is refused by a creature on top.
	g.WithWriteLock(func() {
		opp.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Bear", TypeLine: "Creature — Bear", Owner: opp.ID, Controller: opp.ID})
	})
	if _, err := effectstest.CastFromHandErr(g, me, "Golem", "Artifact Creature — Golem", "", "", game.CastSpellParams{}); err == nil {
		t.Error("an artifact creature was cast while a creature is on top of a library")
	}
	// Planeswalked away, the ban and the reveal end.
	g.WithWriteLock(func() { _ = g.PlaneswalkForEffect(me.ID) })
	effectstest.PassPriorityAroundTable(t, g)
	if v := g.LibraryTopVisibilityForEffect(opp.ID); v == game.LibraryTopRevealed {
		t.Error("the top card is still revealed after the planeswalk away")
	}
	if _, err := effectstest.CastFromHandErr(g, me, "Shock", "Instant", "", "", game.CastSpellParams{}); err != nil {
		t.Errorf("an instant was refused after the planeswalk away: %v", err)
	}
}

func TestSkybreenChaosCostsLifeForEachCardInHand(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneSkybreen)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	n := len(opp.Hand.Cards)
	if n == 0 {
		t.Fatal("the opponent has no cards in hand")
	}
	life := opp.Life
	rollChaos(t, g, me.ID)
	effectstest.AnswerPickTargetPlayer(t, g, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-n {
		t.Errorf("the target lost %d life, want %d", life-opp.Life, n)
	}
}

var PlaneKessig = effectstest.PlaneFixture{Oracle: "b54d9a4a-1d55-4ceb-96fd-2b1d5e46de14", Name: "Kessig", TypeLine: "Plane — Innistrad"}

func TestKessigPreventsCombatDamageFromNonWerewolves(t *testing.T) {
	requirePlaneRegisteredFull(t, PlaneKessig)
	g, _ := effectstest.NewPlaneGame(t, PlaneKessig)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	wolf := effectstest.SfPush(g, me.ID, "Wolf", "Creature — Human Werewolf", 3, nil)
	bear := effectstest.SfPush(g, me.ID, "Bear", "Creature — Bear", 2, nil)
	shifter := effectstest.SfPush(g, me.ID, "Shifter", "Creature — Shapeshifter", 4, nil, "changeling")
	effectstest.SfAttackHold(t, g, opp.ID, wolf, bear, shifter)
	if lost := effectstest.SfCombat(t, g)[opp.ID]; lost != 7 {
		t.Errorf("the defender lost %d, want 7 (the Werewolf's 3 and the changeling's 4, not the Bear's 2)", lost)
	}
}

func TestKessigChaosMakesYourCreaturesBigTramplingWerewolves(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneKessig)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	bear := effectstest.SfPush(g, me.ID, "Bear", "Creature — Bear", 2, nil)
	theirs := effectstest.SfPush(g, opp.ID, "Their Bear", "Creature — Bear", 2, nil)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := effectstest.MkmMPPT(t, g, bear); p != 4 || !effectstest.P1g2HasKeyword(g, bear, "trample") {
		t.Errorf("my Bear has power %d trample=%v, want 4 with trample", p, effectstest.P1g2HasKeyword(g, bear, "trample"))
	}
	if c := effectstest.TmtB1Card(t, g, bear); !c.HasSubtype("Werewolf") || !c.HasSubtype("Bear") {
		t.Error("my Bear is not a Werewolf Bear")
	}
	if c := effectstest.TmtB1Card(t, g, theirs); c.HasSubtype("Werewolf") {
		t.Error("an opponent's creature became a Werewolf")
	}
	effectstest.SfAttackHold(t, g, opp.ID, bear)
	if lost := effectstest.SfCombat(t, g)[opp.ID]; lost != 4 {
		t.Errorf("the defender lost %d to the Werewolf Bear, want 4", lost)
	}
}

var PlaneMountKeralia = effectstest.PlaneFixture{Oracle: "e0dc9986-1099-4189-bfff-8f41bab9019d", Name: "Mount Keralia", TypeLine: "Plane — Regatha"}

func g053Marked(t *testing.T, g *game.Game, id uuid.UUID) int {
	t.Helper()
	return effectstest.TmtB1Card(t, g, id).DamageMarked
}

func TestMountKeraliaGetsAPressureCounterAtYourEndStep(t *testing.T) {
	requirePlaneRegisteredFull(t, PlaneMountKeralia)
	g, plane := effectstest.NewPlaneGame(t, PlaneMountKeralia)
	effectstest.AdvanceToMain(t, g)
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	up, _ := effectstest.FaceUpPlane(g, PlaneMountKeralia.Oracle)
	if up.InstanceID != plane.InstanceID || up.Counters["pressure"] != 1 {
		t.Errorf("pressure counters %d, want 1", up.Counters["pressure"])
	}
}

func TestMountKeraliaEruptsAsYouPlaneswalkAway(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, PlaneMountKeralia)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	mine := effectstest.SfPush(g, me.ID, "Mine", "Creature — Bear", 2, nil)
	theirs := effectstest.SfPush(g, opp.ID, "Theirs", "Creature — Bear", 2, nil)
	land := effectstest.B12Permanent(g, opp.ID, "Forest", "Basic Land — Forest")
	g.WithWriteLock(func() { g.PutCountersOnFaceUpPlanarCardForEffect(plane.InstanceID, "pressure", 3) })
	life := opp.Life
	g.WithWriteLock(func() { _ = g.PlaneswalkForEffect(me.ID) })
	effectstest.PassPriorityAroundTable(t, g)
	if g053Marked(t, g, mine) != 3 || g053Marked(t, g, theirs) != 3 {
		t.Errorf("damage marked %d and %d, want 3 on each creature", g053Marked(t, g, mine), g053Marked(t, g, theirs))
	}
	if g053Marked(t, g, land) != 0 || opp.Life != life {
		t.Error("a land or a player was dealt damage")
	}
}

func TestMountKeraliaChaosShieldsYourPermanentsForTheGame(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, PlaneMountKeralia)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	mine := effectstest.SfPush(g, me.ID, "Mine", "Creature — Bear", 2, nil)
	theirs := effectstest.SfPush(g, opp.ID, "Theirs", "Creature — Bear", 2, nil)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	// The shield outlives the turn.
	effectstest.ToNextUpkeep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() { g.PutCountersOnFaceUpPlanarCardForEffect(plane.InstanceID, "pressure", 2) })
	g.WithWriteLock(func() { _ = g.PlaneswalkForEffect(g.Seats[g.Turn.ActiveSeat].ID) })
	effectstest.PassPriorityAroundTable(t, g)
	if got := g053Marked(t, g, mine); got != 0 {
		t.Errorf("the chaos controller's creature took %d from Mount Keralia", got)
	}
	if got := g053Marked(t, g, theirs); got != 2 {
		t.Errorf("an opponent's creature took %d, want 2", got)
	}
}
