package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_7765_test.go — #7765: "put a charge counter on
// this" is CounterOnThis, a footprinted step, on Druids' Repository, Door
// of Destinies, Black Market and Weather Maker. Beside a trigger that
// only moves life, the Repository's batch goes on with no CR 603.3b
// prompt, and the counter is placed.

const (
	i7765Repository = "cbbc530f-e51b-423e-b219-23bb580fd834"
	i7765Seeker     = "afb71560-0fc9-4ea5-9d52-d93c17d72519"
)

func TestDruidsRepositoryBesideSanctumSeekerDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	repository := effectstest.B21Push(g, me.ID, "Druids' Repository", "Enchantment", i7765Repository, 0, 0)
	seeker := effectstest.B21Push(g, me.ID, "Sanctum Seeker", "Creature — Vampire Knight", i7765Seeker, 3, 4)
	myLife, theirLife := me.Life, opp.Life
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(seeker, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	if c := effectstest.TriggerOrderPrompt(g); c != nil {
		t.Fatalf("a trigger-order prompt opened: %q", c.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if n := effectstest.CounterCount(g, repository, game.CounterCharge); n != 1 {
		t.Errorf("Druids' Repository has %d charge counters, want 1", n)
	}
	if me.Life != myLife+1 || opp.Life != theirLife-1 {
		t.Errorf("life %d and %d, want %d and %d", me.Life, opp.Life, myLife+1, theirLife-1)
	}
}

// Door of Destinies' counter feeds its own anthem ("creatures you control
// of the chosen type get +1/+1 for each charge counter"), so the check
// reads the counter as a change to the rules the batch resolves under and
// still asks beside prowess. That is the check's conservative side, kept.
func TestDoorOfDestiniesBesideProwessStillAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.ToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushNamedTribePermanent(t, g, me.ID, "Door of Destinies", "Artifact", effectstest.DoorOfDestiniesOracle, "Sliver")
	effectstest.PushProwessCreature(g, me.ID, "Monk", 1, 2)
	effectstest.CastCatalogSpell(t, g, "Sliver Surge", "Kindred Instant — Sliver", "", nil)
	c := effectstest.TriggerOrderPromptFor(g, me.ID)
	if c == nil {
		t.Fatal("no trigger-order prompt: the Door's counter changes its anthem")
	}
	if want := "Door of Destinies' trigger changes the rules the other triggers resolve under."; c.TriggerOrderWhy != want {
		t.Errorf("why %q, want %q", c.TriggerOrderWhy, want)
	}
}

// The counter goes on the source only while it is still that permanent:
// a Repository that left the battlefield in response gets nothing.
func TestDruidsRepositoryThatLeftGetsNoCounter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	repository := effectstest.B21Push(g, me.ID, "Druids' Repository", "Enchantment", i7765Repository, 0, 0)
	bear := effectstest.B21Push(g, me.ID, "Bear", "Creature — Bear", "", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(bear, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	g.WithWriteLock(func() {
		if err := g.ExileCardForEffect(repository); err != nil {
			t.Fatal(err)
		}
	})
	effectstest.SettleWithoutPrompts(t, g)
	for _, z := range []*game.Zone{g.Exile, g.Battlefield} {
		for _, c := range z.Cards {
			if c.InstanceID == repository && c.Counters[game.CounterCharge] != 0 {
				t.Errorf("the departed Repository got %d charge counters", c.Counters[game.CounterCharge])
			}
		}
	}
}
