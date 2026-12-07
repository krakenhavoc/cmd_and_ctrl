package testss82v

import (
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// seam9_03_dice_three_test.go — S9-03 dice III (#6479) and the h009–h010
// cards built on it. Every roll goes through the dice door and every answer
// through the prompt a player would see.

const (
	s903BigIdea   = "976fb4c7-f330-4b8b-8f87-e6839d9a2880"
	s903Centaur   = "d9590455-974f-4b7c-a1ec-fd52e3ba0618"
	s903Sprock    = "c1b73bc0-770d-4b58-b077-b47cc82d2438"
	s903Whacker   = "af1779f8-790e-4606-a02d-9eb4589d58cf"
	s903Boarding  = "68a9565e-0000-49c9-8036-bc242d6d465e"
	s903Ricochet  = "6fef4204-8fa8-4225-96c7-2394ed3a9ed5"
	s903LavaSpike = "2837888c-bfa8-4955-9334-0605ad409f7e"
	s903Ferris    = "9a41a4ad-944f-4326-b53b-1176f98bcce4"
)

func TestSeam9_03CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		s903BigIdea:  "The Big Idea",
		s903Centaur:  "Centaur of Attention",
		s903Sprock:   "Socketed Sprocketer",
		s903Whacker:  "Vedalken Squirrel-Whacker",
		s903Boarding: "Priority Boarding",
		s903Ricochet: "Ricochet",
		s903Ferris:   "Ferris Wheel",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// s903Roll has `who` roll n d<sides> through the dice door.
func s903Roll(t *testing.T, g *game.Game, who uuid.UUID, sides, n int) {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.RollDiceThenForEffect(game.DiceRoll{Player: who, Sides: sides, N: n}); err != nil {
			t.Fatalf("roll: %v", err)
		}
	})
}

// s903Rolls are the EventRollDie announced since `from`.
func s903Rolls(g *game.Game, from int) []game.Event {
	var out []game.Event
	g.ReadSnapshot(func() {
		for _, ev := range g.Events[from:] {
			if ev.Kind == game.EventRollDie {
				out = append(out, ev)
			}
		}
	})
	return out
}

// s903Prompt is the open option pick whose key starts with prefix, or nil.
func s903Prompt(g *game.Game, prefix string) *game.PendingChoice {
	var out *game.PendingChoice
	g.ReadSnapshot(func() {
		for _, c := range g.PendingChoices {
			if c != nil && strings.HasPrefix(c.PickThen, prefix) {
				cp := *c
				out = &cp
			}
		}
	})
	return out
}

func s903Answer(t *testing.T, g *game.Game, c *game.PendingChoice, i int) {
	t.Helper()
	if err := g.ResolveOptionPick(c.ID, c.Chooser, i); err != nil {
		t.Fatalf("answer %d to %q: %v", i, c.Reason, err)
	}
}

// s903Restore round-trips the table through a snapshot.
func s903Restore(t *testing.T, g *game.Game) *game.Game {
	t.Helper()
	return effectstest.RestoreThroughJSON(t, g)
}

func s903Tokens(g *game.Game, owner uuid.UUID, name string) []uuid.UUID {
	var out []uuid.UUID
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Controller == owner && c.IsToken() && c.Name == name {
				out = append(out, c.InstanceID)
			}
		}
	})
	return out
}

// --- The Big Idea -----------------------------------------------------------

func s903PushBigIdea(t *testing.T, g *game.Game, me *game.Player) (uuid.UUID, []uuid.UUID) {
	t.Helper()
	idea := effectstest.PushCatalogPermanent(g, me.ID, "The Big Idea", "Legendary Creature — Brainiac Villain", s903BigIdea, false)
	var brains []uuid.UUID
	for i := 0; i < 2; i++ {
		brains = append(brains, effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
			InstanceID: uuid.New(), Name: "Brainiac", TypeLine: "Token Creature — Brainiac",
			PrintedPTKnown: true, Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID,
		}))
	}
	return idea, brains
}

// Tapping three Brainiacs (The Big Idea among them) makes the next d6 two
// d6 totalled: one die is announced, its result 2 to 12, and the next roll
// after that is an ordinary d6. A d20 in between leaves it waiting.
func TestBigIdeaNextSixSidedDieIsTwoTotalled(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	idea, brains := s903PushBigIdea(t, g, me)
	if err := g.ActivateCatalogAbility(me.ID, idea, 1, game.ActivateAbilityParams{TapIDs: brains[:1]}); err == nil {
		t.Fatal("activated tapping two Brainiacs")
	}
	big := 0
	for round := 0; round < 12; round++ {
		g.WithWriteLock(func() {
			for _, id := range append([]uuid.UUID{idea}, brains...) {
				_ = g.UntapTargetForEffect(id)
			}
		})
		if err := g.ActivateCatalogAbility(me.ID, idea, 1, game.ActivateAbilityParams{TapIDs: append([]uuid.UUID{idea}, brains...)}); err != nil {
			t.Fatalf("activate: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		from := len(g.Events)
		s903Roll(t, g, me.ID, 20, 1)
		if ev := s903Rolls(g, from); len(ev) != 1 || ev[0].Amount > 20 {
			t.Fatalf("d20 %+v", ev)
		}
		from = len(g.Events)
		s903Roll(t, g, me.ID, 6, 2)
		ev := s903Rolls(g, from)
		if len(ev) != 2 {
			t.Fatalf("announced %+v, want two dice", ev)
		}
		if ev[0].Amount < 2 || ev[0].Amount > 12 || ev[1].Amount < 1 || ev[1].Amount > 6 {
			t.Fatalf("dice %d and %d: want a total of two d6 and a d6", ev[0].Amount, ev[1].Amount)
		}
		if ev[0].Amount > 6 {
			big++
		}
		from = len(g.Events)
		s903Roll(t, g, me.ID, 6, 1)
		if ev := s903Rolls(g, from); len(ev) != 1 || ev[0].Amount > 6 {
			t.Fatalf("the replacement was not spent: %+v", ev)
		}
	}
	if big == 0 {
		t.Error("twelve totals and none above 6")
	}
}

// An opponent's d6 is not "you"; the replacement survives a restore.
func TestBigIdeaWaitsForItsControllersRollAcrossARestore(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me, them := g.Seats[0], g.Seats[1]
	idea, brains := s903PushBigIdea(t, g, me)
	if err := g.ActivateCatalogAbility(me.ID, idea, 1, game.ActivateAbilityParams{TapIDs: append([]uuid.UUID{idea}, brains...)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for i := 0; i < 20; i++ {
		from := len(g.Events)
		s903Roll(t, g, them.ID, 6, 1)
		if ev := s903Rolls(g, from); len(ev) != 1 || ev[0].Amount > 6 {
			t.Fatalf("an opponent's d6 used it: %+v", ev)
		}
	}
	g = s903Restore(t, g)
	me = g.Seats[0]
	seen := false
	for i := 0; i < 30 && !seen; i++ {
		// A fresh record each time until a total above 6 shows.
		from := len(g.Events)
		s903Roll(t, g, me.ID, 6, 1)
		ev := s903Rolls(g, from)
		if len(ev) != 1 {
			t.Fatalf("announced %+v", ev)
		}
		if i == 0 && ev[0].Amount < 2 {
			t.Fatalf("restored replacement rolled %d, want a total of two dice", ev[0].Amount)
		}
		seen = ev[0].Amount > 6
		g.WithWriteLock(func() { g.RollTwoSummedNextTimeForEffect(idea, me.ID, "test") })
	}
	if !seen {
		t.Error("no total above 6")
	}
}

// The first ability makes as many Brainiacs as the d6 shows.
func TestBigIdeaRollsForBrainiacs(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	idea, _ := s903PushBigIdea(t, g, me)
	g.WithWriteLock(func() {
		me.ManaPool.AddMana(game.ManaToken{Color: "R"}, game.ManaToken{Color: "B"}, game.ManaToken{Color: "C"}, game.ManaToken{Color: "C"})
	})
	before := len(s903Tokens(g, me.ID, "Brainiac"))
	from := len(g.Events)
	if err := g.ActivateCatalogAbility(me.ID, idea, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	rolls := effectstest.S5682Rolls(t, g, from, me.ID, idea, 6)
	if len(rolls) != 1 {
		t.Fatalf("rolled %v", rolls)
	}
	if got := len(s903Tokens(g, me.ID, "Brainiac")) - before; got != rolls[0] {
		t.Errorf("%d Brainiacs, want %d", got, rolls[0])
	}
}

// --- Centaur of Attention ---------------------------------------------------

func s903Stored(g *game.Game, id uuid.UUID) []int {
	var out []int
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID == id {
				out = append([]int(nil), c.StoredDice...)
			}
		}
	})
	return out
}

func s903MostOfOne(xs []int) int {
	counts, best := map[int]int{}, 0
	for _, v := range xs {
		counts[v]++
		best = max(best, counts[v])
	}
	return best
}

// Cast, it rolls five d6 as it enters, stores the kept results and gets
// +X/+X for the most common one.
func TestCentaurOfAttentionStoresFiveResults(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	from := len(g.Events)
	centaur := effectstest.CastFromHandForTest(t, g, me, "Centaur of Attention", "Creature — Centaur Performer", "{3}{G}{G}", s903Centaur, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	rolls := effectstest.S5682Rolls(t, g, from, me.ID, centaur, 6)
	stored := s903Stored(g, centaur)
	if len(rolls) != 5 || len(stored) != 5 {
		t.Fatalf("rolled %v, stored %v; want five of each", rolls, stored)
	}
	for i := range rolls {
		if rolls[i] != stored[i] {
			t.Fatalf("stored %v, rolled %v", stored, rolls)
		}
	}
	x := s903MostOfOne(stored)
	base := 0
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID == centaur {
				base = c.Power
			}
		}
	})
	if p, tough := effectstest.EffectivePTOf(t, g, centaur); p != base+x || tough != base+x {
		t.Errorf("%d/%d, want %d/%d", p, tough, base+x, base+x)
	}
}

// At the beginning of combat its controller picks results to reroll, one
// at a time (the question survives a restore); only those are rolled, and
// each new result is stored where the old one was. Declining rolls nothing.
func TestCentaurOfAttentionRerollsTheChosenResults(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	centaur := effectstest.PushCatalogPermanent(g, me.ID, "Centaur of Attention", "Creature — Centaur Performer", s903Centaur, false)
	g.WithWriteLock(func() { g.SetStoredDiceForEffect(centaur, []int{1, 2, 2, 5, 6}) })
	if p, _ := effectstest.EffectivePTOf(t, g, centaur); p != 3 {
		t.Fatalf("power %d with two 2s stored on a 1/1, want 3", p)
	}
	effectstest.AdvanceToStepInTurn(t, g, game.StepBeginCombat)
	from := len(g.Events)
	effectstest.PassPriorityAroundTable(t, g)
	c := s903Prompt(g, "dice/reroll-stored")
	if c == nil || c.Chooser != me.ID || len(c.PickOptions) != 6 {
		t.Fatalf("prompt %+v, want the five results offered", c)
	}
	s903Answer(t, g, c, 1) // the 1
	g = s903Restore(t, g)
	c = s903Prompt(g, "dice/reroll-stored")
	if c == nil || len(c.PickOptions) != 5 || !strings.Contains(c.PickOptions[3].Label, "stored 5") {
		t.Fatalf("after one pick %+v, want the other four offered", c)
	}
	s903Answer(t, g, c, 3) // the 5
	c = s903Prompt(g, "dice/reroll-stored")
	if c == nil || !strings.Contains(c.PickOptions[0].Label, "2 chosen") {
		t.Fatalf("prompt %+v", c)
	}
	s903Answer(t, g, c, 0)
	rolls := s903Rolls(g, from)
	stored := s903Stored(g, centaur)
	if len(rolls) != 2 || len(stored) != 5 {
		t.Fatalf("rolled %+v, stored %v; want two dice and five results", rolls, stored)
	}
	want := []int{rolls[0].Amount, 2, 2, rolls[1].Amount, 6}
	for i := range want {
		if stored[i] != want[i] {
			t.Fatalf("stored %v, want %v", stored, want)
		}
	}
	// Next turn, declining rolls nothing.
	effectstest.AdvanceToUpkeepOf(t, g, seat)
	effectstest.AdvanceToStepInTurn(t, g, game.StepBeginCombat)
	from = len(g.Events)
	effectstest.PassPriorityAroundTable(t, g)
	if c := s903Prompt(g, "dice/reroll-stored"); c != nil {
		s903Answer(t, g, c, 0)
	}
	if got := s903Rolls(g, from); len(got) != 0 {
		t.Fatalf("declined and rolled %+v", got)
	}
}

// A new object stores nothing and gets +0/+0 (CR 400.7).
func TestCentaurOfAttentionNewObjectStoresNothing(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	centaur := effectstest.PushCatalogPermanent(g, me.ID, "Centaur of Attention", "Creature — Centaur Performer", s903Centaur, false)
	g.WithWriteLock(func() { g.SetStoredDiceForEffect(centaur, []int{4, 4, 4, 1, 2}) })
	if p, _ := effectstest.EffectivePTOf(t, g, centaur); p != 4 {
		t.Fatalf("power %d with three 4s on a 1/1, want 4", p)
	}
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, centaur); err != nil {
		t.Fatalf("bounce: %v", err)
	}
	var stored []int
	g.ReadSnapshot(func() {
		for _, c := range me.Hand.Cards {
			if c.InstanceID == centaur {
				stored = c.StoredDice
			}
		}
	})
	if len(stored) != 0 {
		t.Fatalf("a card in hand keeps %v", stored)
	}
}

// --- Socketed Sprocketer ----------------------------------------------------

// {T} empties the store and installs one new d6.
func TestSocketedSprocketerInstallsOneResult(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	sp := effectstest.PushCatalogPermanent(g, me.ID, "Socketed Sprocketer", "Artifact Creature — Cyborg Knight", s903Sprock, false)
	g.WithWriteLock(func() { g.SetStoredDiceForEffect(sp, []int{2, 5}) })
	from := len(g.Events)
	if err := g.ActivateCatalogAbility(me.ID, sp, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for c := s903Prompt(g, "dice/modify"); c != nil; c = s903Prompt(g, "dice/modify") {
		s903Answer(t, g, c, 0)
	}
	rolls := effectstest.S5682Rolls(t, g, from, me.ID, sp, 6)
	if got := s903Stored(g, sp); len(rolls) != 1 || len(got) != 1 || got[0] != rolls[0] {
		t.Fatalf("rolled %v, installed %v; want the one new result", rolls, got)
	}
}

// An installed result may be used for a die its controller rolled, any
// kind of die, and is uninstalled; an opponent's die is not offered.
func TestSocketedSprocketerUsesAnInstalledResult(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me, them := g.Seats[0], g.Seats[1]
	sp := effectstest.PushCatalogPermanent(g, me.ID, "Socketed Sprocketer", "Artifact Creature — Cyborg Knight", s903Sprock, false)
	g.WithWriteLock(func() { g.SetStoredDiceForEffect(sp, []int{6, 6, 1}) })
	s903Roll(t, g, them.ID, 20, 1)
	if c := s903Prompt(g, "dice/modify"); c != nil {
		t.Fatalf("offered on an opponent's die: %+v", c.PickOptions)
	}
	from := len(g.Events)
	s903Roll(t, g, me.ID, 20, 1)
	c := s903Prompt(g, "dice/modify")
	if c == nil || c.Chooser != me.ID || len(c.PickOptions) != 3 || !strings.Contains(c.PickOptions[1].Label, "stored 6") || !strings.Contains(c.PickOptions[2].Label, "stored 1") {
		t.Fatalf("prompt %+v, want the 6 and the 1 offered", c)
	}
	g = s903Restore(t, g)
	c = s903Prompt(g, "dice/modify")
	s903Answer(t, g, c, 1)
	for c := s903Prompt(g, "dice/modify"); c != nil; c = s903Prompt(g, "dice/modify") {
		s903Answer(t, g, c, 0)
	}
	ev := s903Rolls(g, from)
	if len(ev) != 1 || ev[0].Amount != 6 || ev[0].Sides != 20 {
		t.Fatalf("announced %+v, want a natural 6 on the d20", ev)
	}
	if got := s903Stored(g, sp); len(got) != 2 || got[0] != 6 || got[1] != 1 {
		t.Fatalf("stored %v, want one 6 and the 1 left", got)
	}
}

// "Uninstall a 6: Draw a card" needs an installed 6 and removes it.
func TestSocketedSprocketerUninstallsASixToDraw(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	sp := effectstest.PushCatalogPermanent(g, me.ID, "Socketed Sprocketer", "Artifact Creature — Cyborg Knight", s903Sprock, false)
	g.WithWriteLock(func() { g.SetStoredDiceForEffect(sp, []int{5}) })
	if err := g.ActivateCatalogAbility(me.ID, sp, 1, game.ActivateAbilityParams{}); err == nil {
		t.Fatal("activated with no 6 installed")
	}
	g.WithWriteLock(func() { g.SetStoredDiceForEffect(sp, []int{5, 6}) })
	hand := len(me.Hand.Cards)
	if err := g.ActivateCatalogAbility(me.ID, sp, 1, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if got := s903Stored(g, sp); len(got) != 1 || got[0] != 5 {
		t.Fatalf("stored %v after paying, want the 5", got)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if len(me.Hand.Cards) != hand+1 {
		t.Fatalf("hand %d, want %d", len(me.Hand.Cards), hand+1)
	}
}

// --- Vedalken Squirrel-Whacker ----------------------------------------------

func s903BasePT(g *game.Game, id uuid.UUID) (int, int) {
	var p, tough int
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID == id {
				p, tough = c.BasePower(), c.BaseToughness()
			}
		}
	})
	return p, tough
}

// It enters with the two d6 as its base power and toughness (its own
// entry roll asks no exchange); its controller's next d6 may be exchanged
// with its base power, across a restore; a d20 and an opponent's d6 are
// left alone, and declining changes nothing.
func TestVedalkenSquirrelWhackerExchangesAResult(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	them := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	from := len(g.Events)
	wh := s805PutOntoBattlefield(t, g, me, "Vedalken Squirrel-Whacker", "Creature — Vedalken Guest", s903Whacker, 0, 0)
	if c := s903Prompt(g, "dice/exchange"); c != nil {
		t.Fatalf("its own entry roll asked %+v", c.PickOptions)
	}
	entry := effectstest.S5682Rolls(t, g, from, me.ID, wh, 6)
	if len(entry) != 2 {
		t.Fatalf("entry rolled %v", entry)
	}
	if p, tough := s903BasePT(g, wh); p != entry[0] || tough != entry[1] {
		t.Fatalf("base %d/%d, want %d/%d", p, tough, entry[0], entry[1])
	}
	s903Roll(t, g, them.ID, 6, 1)
	s903Roll(t, g, me.ID, 20, 1)
	if c := s903Prompt(g, "dice/exchange"); c != nil {
		t.Fatalf("offered on a d20 or an opponent's d6: %+v", c.PickOptions)
	}
	// Declining changes nothing.
	from = len(g.Events)
	s903Roll(t, g, me.ID, 6, 1)
	c := s903Prompt(g, "dice/exchange")
	if c == nil || c.Chooser != me.ID || len(c.PickOptions) != 3 {
		t.Fatalf("prompt %+v, want power and toughness offered", c)
	}
	s903Answer(t, g, c, 0)
	if p, tough := s903BasePT(g, wh); p != entry[0] || tough != entry[1] || len(s903Rolls(g, from)) != 1 {
		t.Fatalf("declined and base became %d/%d", p, tough)
	}
	// Exchanging with base power, across a restore.
	from = len(g.Events)
	s903Roll(t, g, me.ID, 6, 2)
	c = s903Prompt(g, "dice/exchange")
	if c == nil || len(c.PickOptions) != 5 {
		t.Fatalf("prompt %+v, want two dice times power and toughness", c)
	}
	g = s903Restore(t, g)
	c = s903Prompt(g, "dice/exchange")
	if c == nil || !strings.Contains(c.PickOptions[3].Label, "die 2") || !strings.Contains(c.PickOptions[3].Label, "base power") {
		t.Fatalf("prompt %+v", c)
	}
	var second int
	if _, err := fmt.Sscanf(c.PickOptions[3].Label, "Vedalken Squirrel-Whacker: exchange the %d", &second); err != nil {
		t.Fatalf("label %q: %v", c.PickOptions[3].Label, err)
	}
	s903Answer(t, g, c, 3)
	if c := s903Prompt(g, "dice/exchange"); c != nil {
		t.Fatalf("asked again: %+v", c.PickOptions)
	}
	ev := s903Rolls(g, from)
	if len(ev) != 2 || ev[1].Amount != entry[0] {
		t.Fatalf("announced %+v, want the second die showing the old base power %d", ev, entry[0])
	}
	if p, tough := s903BasePT(g, wh); p != second || tough != entry[1] {
		t.Fatalf("base %d/%d, want %d/%d", p, tough, second, entry[1])
	}
}

// --- Priority Boarding ------------------------------------------------------

// s903YesToTriggers answers every open optional-trigger question yes and
// resolves the stack.
func s903ResolveSaying(t *testing.T, g *game.Game, yes bool) int {
	t.Helper()
	asked := 0
	for i := 0; i < 20; i++ {
		if ask := effectstest.LatestChoiceOfKind(g, game.PendingChoiceTriggerPrompt); ask != nil {
			asked++
			if err := g.ResolveTriggerPrompt(ask.ID, ask.Chooser, yes); err != nil {
				t.Fatalf("ResolveTriggerPrompt: %v", err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			return asked
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	t.Fatal("the stack did not empty")
	return asked
}

func s903PushTop(g *game.Game, p *game.Player, name, typeLine, cost string) uuid.UUID {
	id := uuid.New()
	g.WithWriteLock(func() {
		p.Library.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: cost, Owner: p.ID, Controller: p.ID})
	})
	return id
}

// A die rolled reveals the top card; a land (mana value 0, less than any
// result) is then exiled and may be played this turn. A second die the same
// turn does nothing.
func TestPriorityBoardingRevealsThenExilesALesserCard(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Priority Boarding", "Enchantment", s903Boarding, false)
	land := s903PushTop(g, me, "Mountain", "Basic Land — Mountain", "")
	from := len(g.Events)
	s903Roll(t, g, me.ID, 6, 1)
	if asked := s903ResolveSaying(t, g, true); asked != 2 {
		t.Fatalf("asked %d questions, want the reveal and the exile", asked)
	}
	revealed := false
	g.ReadSnapshot(func() {
		for _, ev := range g.Events[from:] {
			if ev.Kind == game.EventRevealCards && ev.CardID == land && ev.Amount >= 1 {
				revealed = true
			}
		}
	})
	if !revealed {
		t.Fatal("the land was not revealed with the result")
	}
	if z := effectstest.ZoneOfCard(g, land); z != game.ZoneExile {
		t.Fatalf("the land is in %s, want exile", z)
	}
	s903PushTop(g, me, "Forest", "Basic Land — Forest", "")
	s903Roll(t, g, me.ID, 6, 1)
	if !effectstest.StackFullyEmpty(g) {
		t.Fatal("a second die the same turn triggered it")
	}
}

// A card whose mana value is not less than the result is revealed and
// stays; saying no to the reveal reveals nothing and leaves the turn's
// reveal unspent.
func TestPriorityBoardingLeavesAGreaterCard(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Priority Boarding", "Enchantment", s903Boarding, false)
	big := s903PushTop(g, me, "Big Spell", "Sorcery", "{7}")
	s903Roll(t, g, me.ID, 6, 1)
	if asked := s903ResolveSaying(t, g, false); asked != 1 {
		t.Fatalf("asked %d, want the reveal question", asked)
	}
	s903Roll(t, g, me.ID, 6, 1)
	if asked := s903ResolveSaying(t, g, true); asked != 1 {
		t.Fatalf("asked %d, want only the reveal: 7 is not less than a d6", asked)
	}
	if z := effectstest.ZoneOfCard(g, big); z != game.ZoneLibrary {
		t.Fatalf("the card is in %s", z)
	}
}

// --- Ricochet ---------------------------------------------------------------

// s903ExpectedLowest replays a contest from its announced dice: the first
// round is every roller in order, each later round the players tied for the
// lowest. It returns the winner and how many dice the contest used.
func s903ExpectedLowest(t *testing.T, rolls []game.Event, n int) (uuid.UUID, int) {
	t.Helper()
	used := 0
	for round := 0; round < 50; round++ {
		if used+n > len(rolls) {
			t.Fatalf("the contest ran out of dice: %d used of %d, round of %d", used, len(rolls), n)
		}
		low := rolls[used].RollResult()
		for _, ev := range rolls[used : used+n] {
			low = min(low, ev.RollResult())
		}
		var tied []uuid.UUID
		for _, ev := range rolls[used : used+n] {
			if ev.RollResult() == low {
				tied = append(tied, ev.Actor)
			}
		}
		used += n
		if len(tied) == 1 {
			return tied[0], used
		}
		n = len(tied)
	}
	t.Fatal("no winner in fifty rounds")
	return uuid.Nil, 0
}

// A spell that targets a single player has its target changed to the
// player with the lowest d6, ties rerolled among the tied.
func TestRicochetRetargetsToTheLowestRoll(t *testing.T) {
	for trial := 0; trial < 6; trial++ {
		g := effectstest.InMainPhase(t)
		me := g.Seats[g.Turn.ActiveSeat]
		them := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
		effectstest.PushCatalogPermanent(g, them.ID, "Ricochet", "Enchantment", s903Ricochet, false)
		from := len(g.Events)
		spike := effectstest.CastCatalogSpell(t, g, "Lava Spike", "Sorcery — Arcane", s903LavaSpike, []game.TargetRef{{Kind: game.TargetPlayer, ID: them.ID}})
		var stack int
		g.ReadSnapshot(func() { stack = len(g.StackMeta) })
		if stack != 2 {
			t.Fatalf("%d items on the stack, want the spell and Ricochet's trigger", stack)
		}
		// Resolve only the trigger.
		effectstest.ResolveTopOfStack(t, g)
		rolls := s903Rolls(g, from)
		if len(rolls) < len(g.Seats) {
			t.Fatalf("%d dice for %d players", len(rolls), len(g.Seats))
		}
		for i, ev := range rolls[:len(g.Seats)] {
			want := g.Seats[(g.Turn.ActiveSeat+i)%len(g.Seats)].ID
			if ev.Actor != want || ev.Sides != 6 {
				t.Fatalf("die %d %+v, want a d6 by seat %d in turn order", i, ev, i)
			}
		}
		winner, used := s903ExpectedLowest(t, rolls, len(g.Seats))
		if used != len(rolls) {
			t.Fatalf("%d dice rolled, the contest used %d", len(rolls), used)
		}
		var sole game.TargetRef
		g.ReadSnapshot(func() { sole, _ = g.StackItemSoleTargetForEffect(spike) })
		if sole.Kind != game.TargetPlayer || sole.ID != winner {
			t.Fatalf("the spell targets %+v, want the lowest roller %s", sole, winner)
		}
		_ = me
	}
}

// A spell with no player target does not trigger it.
func TestRicochetIgnoresASpellWithoutAPlayerTarget(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushCatalogPermanent(g, me.ID, "Ricochet", "Enchantment", s903Ricochet, false)
	effectstest.CastFromHandForTest(t, g, me, "Centaur of Attention", "Creature — Centaur Performer", "{3}{G}{G}", s903Centaur, game.CastSpellParams{})
	var stack int
	g.ReadSnapshot(func() { stack = len(g.StackMeta) })
	if stack != 1 {
		t.Fatalf("%d items on the stack, want only the creature spell", stack)
	}
}

// --- Ferris Wheel -----------------------------------------------------------

func s903PhasedOut(g *game.Game, id uuid.UUID) bool {
	out := false
	g.ReadSnapshot(func() { out = g.PhasedOut != nil && g.PhasedOut.Contains(id) })
	return out
}

// Lit on 4–6: a visit phases the creature out; it stays out through rolls
// of 4 or more (whose visits find no other target) and phases in on a roll
// to visit of 3 or less. Having been phased out with this Attraction, it is
// never its target again.
func TestFerrisWheelPhasesOutUntilALowVisitRoll(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	effectstest.PushAttraction(g, me.ID, "Ferris Wheel", s903Ferris, 4, 5, 6)
	for i := 0; i < 60 && !s903PhasedOut(g, bear); i++ {
		effectstest.RollToVisit(t, g, me.ID)
		effectstest.FrSettle(t, g, effectstest.FrCard(bear))
	}
	if !s903PhasedOut(g, bear) {
		t.Fatal("never visited")
	}
	g = s903Restore(t, g)
	me = g.Seats[0]
	back := false
	for i := 0; i < 60 && !back; i++ {
		r := effectstest.RollToVisit(t, g, me.ID)
		effectstest.FrSettle(t, g)
		back = !s903PhasedOut(g, bear)
		if back != (r <= 3) {
			t.Fatalf("rolled %d and the creature is phased in: %v", r, back)
		}
	}
	if !back {
		t.Fatal("never rolled 3 or less")
	}
	for i := 0; i < 20; i++ {
		effectstest.RollToVisit(t, g, me.ID)
		effectstest.FrSettle(t, g)
		if s903PhasedOut(g, bear) {
			t.Fatal("phased out with this Attraction a second time")
		}
	}
}
