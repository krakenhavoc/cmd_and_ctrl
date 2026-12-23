package game

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

// auto_answer_only_target_test.go — #7492, the owner's decision of
// 2026-12-23: a triggered ability's target with one legal choice is
// picked for a human player and logged, and every other pick is asked.

const onlyTargetOracle = "test-7492-only-target"

// onlyTargetGame is a four-seat game whose active player has a permanent
// with a trigger on every cast that has `spec` for its targets.
func onlyTargetGame(t *testing.T, spec *TargetSpec) (*Game, *Player, uuid.UUID) {
	t.Helper()
	ab := batchAbility(onlyTargetOracle)
	ab.Targets = spec
	withCatalogTriggers(t, func(id string) []TriggeredAbility {
		switch id {
		case onlyTargetOracle:
			return []TriggeredAbility{ab}
		case batchTargetedOracle, batchModalOracle:
			return []TriggeredAbility{batchAbility(id)}
		}
		return nil
	})
	g := newFourPlayerActiveGame(t)
	p := g.Seats[g.Turn.ActiveSeat]
	return g, p, pushBatchSource(g, p, onlyTargetOracle)
}

func creatureClause(minPicks, maxPicks int) *TargetSpec {
	return &TargetSpec{
		Mode: "creature", Label: "target creature", Zones: []ZoneKind{ZoneBattlefield},
		CardOK: func(_ *Game, _ uuid.UUID, c Card, _ ZoneKind) bool { return c.IsCreature() },
		Min:    minPicks, Max: maxPicks,
	}
}

func pushTargetBear(g *Game, p *Player) uuid.UUID {
	return pushBattlefieldForTest(g, p.ID, "Bear", "Creature — Bear", "")
}

// wantAsked fails unless c is open, unmarked and not answered for its
// chooser.
func wantAsked(t *testing.T, g *Game, c *PendingChoice) {
	t.Helper()
	if c == nil {
		t.Fatal("no target prompt")
	}
	if id, _, ok := g.NextAutoAnswer(); ok {
		t.Fatalf("%v is answered automatically, want the player asked", id)
	}
	if _, err := g.AutoAnswer(c.ID); !errors.Is(err, ErrNotAutoAnswerable) {
		t.Fatalf("AutoAnswer = %v, want ErrNotAutoAnswerable", err)
	}
	if choiceByID(g, c.ID) == nil {
		t.Fatal("the prompt is gone")
	}
}

func eventBySeq(g *Game, seq uint64) *Event {
	for i := range g.Events {
		if g.Events[i].Seq == seq {
			return &g.Events[i]
		}
	}
	return nil
}

func TestATriggersOnlyLegalTargetIsPickedAndLogged(t *testing.T) {
	g, p, src := onlyTargetGame(t, creatureClause(1, 1))
	bear := pushTargetBear(g, g.Seats[(g.Turn.ActiveSeat+1)%4])
	fireBatch(g, p)
	prompt := openPickTarget(g, p.ID)
	id, chooser, ok := g.NextAutoAnswer()
	if !ok || prompt == nil || id != prompt.ID || chooser != p.ID {
		t.Fatalf("NextAutoAnswer = %v %v %v, want the target prompt", id, chooser, ok)
	}
	seq, err := g.AutoAnswer(id)
	if err != nil {
		t.Fatal(err)
	}
	item := stackItemFrom(g, src)
	if item == nil || len(item.Targets) != 1 || item.Targets[0].ID != bear {
		t.Fatalf("item = %+v, want it on the stack aimed at the bear", item)
	}
	ev := eventBySeq(g, seq)
	if ev == nil || ev.Kind != EventAutoAnswer || ev.Actor != p.ID || ev.Source != src ||
		ev.Call != AutoAnswerCallTarget || ev.Target != bear || ev.AnswerKey != "" {
		t.Errorf("event = %+v, want the player's target pick with no key", ev)
	}
}

func TestATriggersOnlyLegalPlayerIsPicked(t *testing.T) {
	spec := &TargetSpec{Mode: "player", Label: "target player", Players: true, Min: 1, Max: 1}
	g, p, src := onlyTargetGame(t, spec)
	var only uuid.UUID
	spec.PlayerOK = func(_ *Game, _ uuid.UUID, target *Player) bool { return target.ID == only }
	only = g.Seats[(g.Turn.ActiveSeat+2)%4].ID
	fireBatch(g, p)
	id, _, ok := g.NextAutoAnswer()
	if !ok {
		t.Fatal("the only legal player is not picked")
	}
	if _, err := g.AutoAnswer(id); err != nil {
		t.Fatal(err)
	}
	if item := stackItemFrom(g, src); item == nil || len(item.Targets) != 1 || item.Targets[0] != (TargetRef{Kind: TargetPlayer, ID: only}) {
		t.Errorf("item = %+v, want it aimed at the only legal player", item)
	}
}

// Every pick the owner's decision leaves with the player.
func TestATargetPickThatIsStillAsked(t *testing.T) {
	one := func(change func(*TargetSpec)) *TargetSpec {
		spec := creatureClause(1, 1)
		if change != nil {
			change(spec)
		}
		return spec
	}
	for _, tc := range []struct {
		name  string
		spec  *TargetSpec
		setup func(g *Game, p *Player)
		after func(g *Game, p *Player, c *PendingChoice)
	}{
		{name: "two legal targets", spec: one(nil), setup: func(g *Game, p *Player) { pushTargetBear(g, p) }},
		{name: "up to one", spec: creatureClause(0, 1)},
		{name: "a divided amount", spec: one(func(s *TargetSpec) { s.Divide = &DivideSpec{Total: 2} })},
		{name: "a first clause with a second behind it", spec: one(func(s *TargetSpec) {
			s.Rest = []TargetClause{{Mode: "player", Label: "target player", Players: true, Min: 1, Max: 1}}
		})},
		{name: "a bot", spec: one(nil), after: func(_ *Game, p *Player, _ *PendingChoice) { p.IsBot = true }},
		{name: "a player who has left", spec: one(nil), after: func(_ *Game, p *Player, _ *PendingChoice) { p.Eliminated = true }},
		{name: "a player another player controls", spec: one(nil), after: func(g *Game, p *Player, _ *PendingChoice) {
			g.PlayerControls = append(g.PlayerControls, PlayerControl{
				Controller: g.Seats[(g.Turn.ActiveSeat+1)%4].ID, Controlled: p.ID, Until: ControlUntilTurn, Stage: ControlTurn, TurnSeq: g.Turn.Seq,
			})
		}},
		{name: "a pick for another player's ability", spec: one(nil), after: func(g *Game, p *Player, c *PendingChoice) {
			c.PickTargetFor = g.Seats[(g.Turn.ActiveSeat+1)%4].ID
		}},
		{name: "a loop notice", spec: one(nil), after: func(g *Game, _ *Player, _ *PendingChoice) {
			g.LoopNotice = &LoopNotice{}
		}},
		{name: "a target that has arrived since the prompt was offered", spec: one(nil), after: func(g *Game, p *Player, _ *PendingChoice) {
			pushTargetBear(g, p)
		}},
		{name: "a prompt that announces no trigger", spec: one(nil), after: func(g *Game, p *Player, _ *PendingChoice) {
			g.WithWriteLock(func() {
				g.QueueChoiceForEffect(PendingChoice{Kind: PendingChoiceScry, Chooser: p.ID, Count: 1})
			})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, p, _ := onlyTargetGame(t, tc.spec)
			pushTargetBear(g, g.Seats[(g.Turn.ActiveSeat+1)%4])
			if tc.setup != nil {
				tc.setup(g, p)
			}
			fireBatch(g, p)
			c := openPickTarget(g, p.ID)
			if c == nil {
				t.Fatal("no target prompt")
			}
			if tc.after != nil {
				tc.after(g, p, c)
			}
			wantAsked(t, g, c)
			if c.AskedByHand != "" {
				t.Errorf("marked asked by hand (%q): it may have one answer later", c.AskedByHand)
			}
		})
	}
}

// The second clause of a two-clause ability is asked too, though the
// first pick leaves it one candidate.
func TestALaterClauseLeftOneTargetIsStillAsked(t *testing.T) {
	g, p, _ := onlyTargetGame(t, batchAbility(batchTwoClauseOracle).Targets)
	first := pushTargetBear(g, p)
	second := pushTargetBear(g, p)
	fireBatch(g, p)
	c := openPickTarget(g, p.ID)
	if err := g.ResolvePickTarget(c.ID, p.ID, TargetRef{Kind: TargetCard, ID: first}); err != nil {
		t.Fatal(err)
	}
	c = openPickTarget(g, p.ID)
	if c == nil || len(c.PickTargetCards) != 1 || c.PickTargetCards[0] != second {
		t.Fatalf("second clause = %+v, want the other bear alone", c)
	}
	wantAsked(t, g, c)
}

// A target in a hidden zone would be announced by the log line.
func TestAnOnlyTargetInAHandIsStillAsked(t *testing.T) {
	spec := creatureClause(1, 1)
	spec.Zones = []ZoneKind{ZoneHand}
	g, p, _ := onlyTargetGame(t, spec)
	for _, s := range g.Seats {
		s.Hand.Cards = nil
	}
	p.Hand.PushTop(Card{InstanceID: uuid.New(), Name: "Bear", TypeLine: "Creature — Bear", Owner: p.ID, Controller: p.ID})
	fireBatch(g, p)
	wantAsked(t, g, openPickTarget(g, p.ID))
}

// #7468: a later player's only target isn't picked until the players
// before them have chosen.
func TestAnOnlyTargetWaitsForTheEarlierPlayer(t *testing.T) {
	g, ap, _ := onlyTargetGame(t, creatureClause(1, 1))
	nap := g.Seats[(g.Turn.ActiveSeat+1)%4]
	pushBatchSource(g, ap, batchTargetedOracle)
	napSrc := pushBatchSource(g, nap, onlyTargetOracle)
	bear := pushTargetBear(g, nap)
	fireBatch(g, ap)

	id, chooser, ok := g.NextAutoAnswer()
	if !ok || chooser != ap.ID {
		t.Fatalf("first automatic pick is %v's (%v), want the active player's", chooser, ok)
	}
	if _, err := g.AutoAnswer(id); err != nil {
		t.Fatal(err)
	}
	mine, theirs := openPickTarget(g, ap.ID), openPickTarget(g, nap.ID)
	if mine == nil || theirs == nil {
		t.Fatal("want the active player's other trigger and the next player's open")
	}
	wantAsked(t, g, theirs)
	if err := g.ResolvePickTarget(mine.ID, ap.ID, TargetRef{Kind: TargetPlayer, ID: nap.ID}); err != nil {
		t.Fatal(err)
	}
	if id, chooser, ok = g.NextAutoAnswer(); !ok || id != theirs.ID || chooser != nap.ID {
		t.Fatalf("NextAutoAnswer = %v %v %v, want the next player's pick now", id, chooser, ok)
	}
	if _, err := g.AutoAnswer(id); err != nil {
		t.Fatal(err)
	}
	// The active player's two triggers are still to be ordered, so the batch
	// is built and not yet on the stack.
	if item := pendingFrom(g, napSrc); item == nil || len(item.Targets) != 1 || item.Targets[0].ID != bear {
		t.Errorf("item = %+v, want it built and aimed at the bear", item)
	}
}

// An undone pick stays the player's, across a copy, a state check and a
// restore.
func TestAnUndoneOnlyTargetIsAskedByHand(t *testing.T) {
	g, p, src := onlyTargetGame(t, creatureClause(1, 1))
	bear := pushTargetBear(g, p)
	fireBatch(g, p)
	prompt := openPickTarget(g, p.ID)
	pre := g.Clone()
	if _, err := g.AutoAnswer(prompt.ID); err != nil {
		t.Fatal(err)
	}
	g.RestoreFrom(pre)
	g.MarkAskedByHand(prompt.ID, AskedByHandUndone)
	g.WithWriteLock(func() { g.runStateChecksLocked() })
	c := openPickTarget(g.Clone(), p.ID)
	if c == nil || c.AskedByHand != AskedByHandUndone {
		t.Fatalf("prompt = %+v, want it open and marked undone", c)
	}
	wantAsked(t, g, c)
	if err := g.ResolvePickTarget(c.ID, p.ID, TargetRef{Kind: TargetCard, ID: bear}); err != nil {
		t.Fatalf("the player's own pick: %v", err)
	}
	if stackItemFrom(g, src) == nil {
		t.Error("the trigger did not reach the stack")
	}
}
