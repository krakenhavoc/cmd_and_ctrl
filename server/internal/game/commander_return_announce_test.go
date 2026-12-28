package game

import (
	"errors"
	"slices"
	"testing"

	"github.com/google/uuid"
)

// commander_return_announce_test.go — #9496, ADR 0115 decision 3. CR 704.3
// performs the state-based actions, CR 903.9a's question among them, before
// a waiting trigger goes on the stack, and its targets are chosen as it does
// (CR 603.3d). So a trigger's announcement waits for the question.

const cra9496Oracle = "test-9496-retriever"

func cra9496Return(source *Card) *StackItem {
	return newTriggeredItemForTest(source, "return a card", func(*Game, *StackItem) error { return nil })
}

// cra9496Catalog gives the oracle "When this creature dies, return target
// card named Test Commander or Relic from a graveyard", needing minTargets.
func cra9496Catalog(t *testing.T, minTargets int) {
	withCatalogTriggers(t, func(id string) []TriggeredAbility {
		if id != cra9496Oracle {
			return nil
		}
		return []TriggeredAbility{{
			Watches: []EventKind{EventLTB},
			AppliesTo: func(ev Event, source *Card, _ Characteristic, _ *Game) bool {
				return ev.CardID == source.InstanceID && ev.NewZone == ZoneGraveyard
			},
			Targets: &TargetSpec{
				Mode: "card", Label: "target card in a graveyard", Zones: []ZoneKind{ZoneGraveyard},
				CardOK: func(_ *Game, _ uuid.UUID, c Card, _ ZoneKind) bool {
					return c.IsCommander || c.Name == "Relic"
				},
				Min: minTargets, Max: 1,
			},
			Build: func(_ Event, source *Card, _ Characteristic, _ *Game) *StackItem { return cra9496Return(source) },
		}}
	})
}

// cra9496Die deals each creature lethal damage and runs the checks.
func cra9496Die(g *Game, ids ...uuid.UUID) {
	g.WithWriteLock(func() {
		for _, id := range ids {
			findBattlefieldCard(g, id).DamageMarked = 2
		}
	})
	runChecks(g)
}

func answerReturn(t *testing.T, g *Game, commander, owner uuid.UUID, apply bool) {
	t.Helper()
	for _, c := range commanderReturnPrompts(g) {
		if c.Source == commander {
			if err := g.ResolveCommanderReturn(c.ID, owner, apply); err != nil {
				t.Fatalf("ResolveCommanderReturn: %v", err)
			}
			return
		}
	}
	t.Fatal("no commander_return prompt for that commander")
}

func TestADiesTargetIsChosenAfterTheCommanderQuestion(t *testing.T) {
	for _, tc := range []struct {
		name                string
		ownerSeat           int
		home, relic         bool
		minTargets          int
		wantAsked, wantItem bool
	}{
		{name: "my commander goes home, nothing else to take", home: true, minTargets: 1},
		{name: "my commander stays", minTargets: 1, wantAsked: true},
		{name: "my commander goes home, another card to take", home: true, relic: true, minTargets: 1, wantAsked: true},
		{name: "my commander stays beside another card", relic: true, minTargets: 1, wantAsked: true},
		{name: "another player's commander goes home", ownerSeat: 1, home: true, minTargets: 1},
		{name: "another player's commander stays", ownerSeat: 1, minTargets: 1, wantAsked: true},
		{name: "up to one, the commander goes home", home: true, wantItem: true},
		{name: "up to one, the commander stays", wantAsked: true},
		{name: "up to one, the commander goes home, another card to take", home: true, relic: true, wantAsked: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cra9496Catalog(t, tc.minTargets)
			g := newActiveGame(t)
			me, owner := g.Seats[0], g.Seats[tc.ownerSeat]
			retriever := tt8096Creature(g, me.ID, "Test Retriever", cra9496Oracle)
			commander := commanderOnBattlefield(g, owner.ID, owner.ID)
			relic := uuid.New()
			if tc.relic {
				me.Graveyard.PushTop(Card{InstanceID: relic, Name: "Relic", TypeLine: "Artifact", Owner: me.ID, Controller: me.ID})
			}
			cra9496Die(g, retriever, commander)

			pick := findPickTarget(g, me.ID)
			if pick == nil {
				t.Fatal("setup: the trigger's prompt should be queued")
			}
			if w := g.ChoiceWaitsFor(pick); w != owner.ID {
				t.Errorf("the pick waits for %s, want the commander's owner", w)
			}
			ref := TargetRef{Kind: TargetCard, ID: commander}
			if err := g.ResolvePickTarget(pick.ID, me.ID, ref); !errors.Is(err, ErrCommanderReturnOpen) {
				t.Fatalf("an answer during the question gave %v, want ErrCommanderReturnOpen", err)
			}
			answerReturn(t, g, commander, owner.ID, tc.home)

			pick = findPickTarget(g, me.ID)
			if (pick != nil) != tc.wantAsked {
				t.Fatalf("target prompt = %+v, want asked %v", pick, tc.wantAsked)
			}
			item := stackItemFrom(g, retriever)
			if (item != nil) != tc.wantItem {
				t.Fatalf("stack item = %+v, want one %v", item, tc.wantItem)
			}
			if item != nil && len(item.Targets) != 0 {
				t.Errorf("targets = %v, want none", item.Targets)
			}
			if pick == nil {
				if len(g.PendingChoices) != 0 || g.Turn.PriorityHolder == NoPriority {
					t.Errorf("the table should move on: %d prompts, priority %d", len(g.PendingChoices), g.Turn.PriorityHolder)
				}
				return
			}
			if g.ChoiceWaitsFor(pick) != uuid.Nil {
				t.Error("the pick still waits")
			}
			if got := hasTargetID(pick.PickTargetCards, commander); got == tc.home {
				t.Errorf("commander offered = %v after home = %v", got, tc.home)
			}
			if got := hasTargetID(pick.PickTargetCards, relic); got != tc.relic {
				t.Errorf("relic offered = %v, want %v", got, tc.relic)
			}
			if tc.home {
				ref.ID = relic
			}
			if err := g.ResolvePickTarget(pick.ID, me.ID, ref); err != nil {
				t.Fatalf("an offered target was refused: %v", err)
			}
			if item := stackItemFrom(g, retriever); item == nil || len(item.Targets) != 1 || item.Targets[0].ID != ref.ID {
				t.Errorf("stack item = %+v, want it targeting %s", item, ref.ID)
			}
		})
	}
}

// Three commanders die at once with two other players' triggers. Every
// question is answered before any target is chosen, whichever order the
// owners answer in, and then the players choose in turn order.
func TestDiesTargetsWaitForEveryCommanderQuestion(t *testing.T) {
	for _, order := range [][]int{{0, 1, 2}, {2, 1, 0}, {1, 2, 0}} {
		cra9496Catalog(t, 1)
		g := newFourPlayerActiveGame(t)
		seat := func(i int) *Player { return g.Seats[(g.Turn.ActiveSeat+i)%len(g.Seats)] }
		late, early := seat(2), seat(1)
		lateSrc := tt8096Creature(g, late.ID, "Late Retriever", cra9496Oracle)
		earlySrc := tt8096Creature(g, early.ID, "Early Retriever", cra9496Oracle)
		commanders := make([]uuid.UUID, 3)
		for i := range commanders {
			commanders[i] = commanderOnBattlefield(g, seat(i).ID, seat(i).ID)
		}
		cra9496Die(g, append(slices.Clone(commanders), lateSrc, earlySrc)...)
		if n := len(commanderReturnPrompts(g)); n != 3 {
			t.Fatalf("%d questions, want 3", n)
		}
		for _, i := range order {
			for _, p := range []*Player{early, late} {
				pick := findPickTarget(g, p.ID)
				if pick == nil {
					t.Fatalf("order %v: a trigger was lost before every question was answered", order)
				}
				if err := g.ResolvePickTarget(pick.ID, p.ID, TargetRef{Kind: TargetCard, ID: commanders[1]}); !errors.Is(err, ErrCommanderReturnOpen) {
					t.Fatalf("order %v: a pick during a question gave %v", order, err)
				}
			}
			// Only the second commander stays in its graveyard.
			answerReturn(t, g, commanders[i], seat(i).ID, i != 1)
		}
		for _, p := range []*Player{early, late} {
			pick := findPickTarget(g, p.ID)
			if pick == nil || !slices.Equal(pick.PickTargetCards, commanders[1:2]) {
				t.Fatalf("order %v: pick = %+v, want the one commander that stayed", order, pick)
			}
			if p == early {
				if w := g.ChoiceWaitsFor(findPickTarget(g, late.ID)); w != early.ID {
					t.Errorf("order %v: the later player waits for %s, want the earlier player", order, w)
				}
			}
			if err := g.ResolvePickTarget(pick.ID, p.ID, TargetRef{Kind: TargetCard, ID: commanders[1]}); err != nil {
				t.Fatalf("order %v: %v", order, err)
			}
		}
		if stackItemFrom(g, earlySrc) == nil || stackItemFrom(g, lateSrc) == nil {
			t.Errorf("order %v: both triggers should be on the stack", order)
		}
	}
}

// The owner who is asked leaves the game: the question goes with them, and
// so does the commander (CR 800.4a), so the target is asked without it.
func TestADiesTargetIsAskedWhenTheCommandersOwnerLeaves(t *testing.T) {
	cra9496Catalog(t, 1)
	g := newFourPlayerActiveGame(t)
	me, owner := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	retriever := tt8096Creature(g, me.ID, "Test Retriever", cra9496Oracle)
	commander := commanderOnBattlefield(g, owner.ID, owner.ID)
	relic := uuid.New()
	me.Graveyard.PushTop(Card{InstanceID: relic, Name: "Relic", TypeLine: "Artifact", Owner: me.ID, Controller: me.ID})
	cra9496Die(g, retriever, commander)
	if err := g.Concede(owner.ID); err != nil {
		t.Fatal(err)
	}
	pick := findPickTarget(g, me.ID)
	if pick == nil || g.ChoiceWaitsFor(pick) != uuid.Nil || !slices.Equal(pick.PickTargetCards, []uuid.UUID{relic}) {
		t.Fatal("the pick should be asked now with the relic alone")
	}
	if err := g.ResolvePickTarget(pick.ID, me.ID, TargetRef{Kind: TargetCard, ID: relic}); err != nil {
		t.Fatal(err)
	}
}

// A mode is chosen as the trigger goes on the stack too (CR 603.3c).
func TestADiesModeIsChosenAfterTheCommanderQuestion(t *testing.T) {
	withBatchCatalog(t)
	g := newFourPlayerActiveGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	pushBatchSource(g, me, batchModalOracle)
	commander := commanderOnBattlefield(g, me.ID, me.ID)
	fireBatch(g, g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)])
	cra9496Die(g, commander)
	mode := openModePick(t, g, me.ID)
	if err := g.ResolveModePick(mode.ID, me.ID, []int{1}); !errors.Is(err, ErrCommanderReturnOpen) {
		t.Fatalf("a mode during the question gave %v, want ErrCommanderReturnOpen", err)
	}
	answerReturn(t, g, commander, me.ID, false)
	if err := g.ResolveModePick(mode.ID, me.ID, []int{1}); err != nil {
		t.Fatalf("a mode after the question: %v", err)
	}
}
