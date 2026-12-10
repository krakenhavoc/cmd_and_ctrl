package testsru

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap9_h001_test.go — S82 GAP9 batch h001 (#6479).

const gap9H001Darigaaz = "c10723bf-e007-4ae9-9db1-a9fc6a824a26"

func TestGap9H001CardsAreRegisteredFull(t *testing.T) {
	effectstest.StdRegisteredFull(t, gap9H001Darigaaz, "Darigaaz, Shivan Champion")
}

// At my end step a spellbook card is conjured into exile face down (nobody
// knows it, the log names nothing) with three egg counters; each of my
// upkeeps removes one, and when the last goes it enters the battlefield
// under my control, face up.
func TestGap9H001DarigaazHatchesAnEggOverThreeUpkeeps(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	effectstest.B12Push(g, me.ID, "Darigaaz, Shivan Champion", "Legendary Creature — Dragon", gap9H001Darigaaz, 5, 5)
	before := map[uuid.UUID]bool{}
	for _, c := range g.Exile.Cards {
		before[c.InstanceID] = true
	}
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	var egg uuid.UUID
	for _, c := range g.Exile.Cards {
		if !before[c.InstanceID] {
			egg = c.InstanceID
		}
	}
	if egg == uuid.Nil {
		t.Fatal("nothing was conjured into exile")
	}
	c, _ := g.LookupCardForEffect(egg)
	if !c.FaceDown || c.Owner != me.ID || c.Counters["egg"] != 3 {
		t.Fatalf("conjured card face down %v owner %v eggs %d, want face down, mine, 3", c.FaceDown, c.Owner == me.ID, c.Counters["egg"])
	}
	if !slices.Contains(effects.Spellbook("Darigaaz, Shivan Champion"), c.Name) {
		t.Fatalf("conjured %q, not a card of the spellbook", c.Name)
	}
	for _, p := range g.Seats {
		if c.IsKnownTo(p.ID) {
			t.Errorf("player %s knows the face-down egg", p.ID)
		}
	}
	for _, ev := range g.Events {
		if ev.Kind == game.EventConjured && ev.Label != "" {
			t.Errorf("the log named the face-down card: %q", ev.Label)
		}
	}
	for want := 2; want >= 1; want-- {
		gap9H001NextUpkeep(t, g, seat)
		if got, _ := g.LookupCardForEffect(egg); !g.Exile.Contains(egg) || got.Counters["egg"] != want {
			t.Fatalf("after an upkeep: exiled %v, %d egg counters, want %d", g.Exile.Contains(egg), got.Counters["egg"], want)
		}
	}
	gap9H001NextUpkeep(t, g, seat)
	if g.Exile.Contains(egg) {
		t.Fatal("the egg is still in exile with no egg counters")
	}
	var hatched *game.Card
	for i := range g.Battlefield.Cards {
		if b := &g.Battlefield.Cards[i]; b.Name == c.Name && b.Conjured {
			hatched = b
		}
	}
	if hatched == nil || hatched.FaceDown || hatched.Controller != me.ID {
		t.Fatalf("the hatched %s is %+v, want it face up on my battlefield", c.Name, hatched)
	}
}

// gap9H001NextUpkeep leaves the current step and settles the stack at the
// seat's next upkeep. The egg is a random spellbook card, and one of them
// (Skarrgan Hellkite) asks for its riot choice as it hatches: that is
// answered (the counter), so which card was conjured does not decide the
// test.
func gap9H001NextUpkeep(t *testing.T, g *game.Game, seat int) {
	t.Helper()
	effectstest.PassPriorityAroundTable(t, g)
	if _, err := g.AdvanceStep(); err != nil {
		t.Fatalf("AdvanceStep: %v", err)
	}
	effectstest.AdvanceToUpkeepOfSeat(t, g, seat)
	for i := 0; i < 8; i++ {
		if effectstest.LatestChoiceOfKind(g, game.PendingChoiceTriggerOrder) != nil {
			effectstest.AnswerAnyTriggerOrderPrompt(t, g, g.Seats[seat].ID)
		}
		if p := effectstest.PendingOfKind(g, game.PendingChoiceEntryRiot); p != nil {
			if err := g.ResolveEntryRiot(p.ID, p.Chooser, true); err != nil {
				t.Fatalf("ResolveEntryRiot: %v", err)
			}
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
}
