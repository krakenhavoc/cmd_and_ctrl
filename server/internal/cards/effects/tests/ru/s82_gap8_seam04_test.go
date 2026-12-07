package testsru

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap8_seam04_test.go — the S8-04 dice modify window's cards (#6479, gap8
// batches g013–g014). Every roll goes through the dice door and every answer
// through the prompt a player would see.

const (
	g8ClamIAm      = "cd60e1c7-7fb0-4331-ad59-1fa4a0ebb786"
	g8Snickering   = "ce20906f-a031-4d5f-972a-62f607570a43"
	g8WallFortune  = "00378902-90f3-465a-b917-23c0e81a7400"
	g8Monitor      = "f59fe075-f507-4a2c-a65c-725ff3084bd0"
	g8NightShift   = "d758fd82-7ccb-441d-a948-0abaf0311892"
	g8Xenosquirrel = "d5c54df9-437e-46e1-94cf-91d9f1d343b6"
)

func TestG8Seam04CardsAreRegisteredFull(t *testing.T) {
	for _, id := range []string{g8ClamIAm, g8Snickering, g8WallFortune, g8Monitor, g8NightShift, g8Xenosquirrel} {
		spec, ok := effects.Lookup(id)
		if !ok {
			t.Errorf("%s is not registered", id)
			continue
		}
		if spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// g8Roll has `who` roll n d<sides> through the dice door.
func g8Roll(t *testing.T, g *game.Game, who uuid.UUID, sides, n int) {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.RollDiceThenForEffect(game.DiceRoll{Player: who, Sides: sides, N: n}); err != nil {
			t.Fatalf("roll: %v", err)
		}
	})
}

// g8ModifyPrompt is the open dice modify prompt, or nil.
func g8ModifyPrompt(g *game.Game) *game.PendingChoice {
	var out *game.PendingChoice
	g.ReadSnapshot(func() {
		for _, c := range g.PendingChoices {
			if c != nil && strings.HasPrefix(c.PickThen, "dice/modify") {
				cp := *c
				out = &cp
			}
		}
	})
	return out
}

func g8Answer(t *testing.T, g *game.Game, c *game.PendingChoice, i int) {
	t.Helper()
	if err := g.ResolveOptionPick(c.ID, c.Chooser, i); err != nil {
		t.Fatalf("answer %d to %q: %v", i, c.Reason, err)
	}
}

// g8Pass passes every open modify prompt.
func g8Pass(t *testing.T, g *game.Game) {
	t.Helper()
	for i := 0; i < 20; i++ {
		c := g8ModifyPrompt(g)
		if c == nil {
			return
		}
		g8Answer(t, g, c, 0)
	}
	t.Fatal("the modify window did not close")
}

func g8RollEvents(g *game.Game, from int) []game.Event {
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

// Clam-I-Am is offered only on a six-sided die showing 3 its controller
// rolled, and the reroll replaces the 3.
func TestG8ClamIAmRerollsAThree(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me, them := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Clam-I-Am", "Creature — Clamfolk", g8ClamIAm, false)
	offered := 0
	for i := 0; i < 40 && offered == 0; i++ {
		from := len(g.Events)
		g8Roll(t, g, me.ID, 6, 1)
		c := g8ModifyPrompt(g)
		if c == nil {
			if ev := g8RollEvents(g, from); len(ev) != 1 || ev[0].Amount == 3 {
				t.Fatalf("a 3 was not offered for a reroll: %+v", ev)
			}
			continue
		}
		offered++
		if len(c.PickOptions) != 2 || !strings.Contains(c.PickOptions[1].Label, "reroll") || !strings.Contains(c.PickOptions[1].Label, "3") {
			t.Fatalf("offer %+v, want a reroll of the 3", c.PickOptions)
		}
		g8Answer(t, g, c, 1)
		g8Pass(t, g)
		if ev := g8RollEvents(g, from); len(ev) != 1 {
			t.Fatalf("announced %+v, want one die", ev)
		}
	}
	if offered == 0 {
		t.Fatal("forty d6 and no 3")
	}
	// An opponent's 3 and a d20 are not its business.
	for i := 0; i < 40; i++ {
		g8Roll(t, g, them.ID, 6, 1)
		if c := g8ModifyPrompt(g); c != nil {
			t.Fatalf("offered on an opponent's roll: %+v", c.PickOptions)
		}
		g8Roll(t, g, me.ID, 20, 1)
		if c := g8ModifyPrompt(g); c != nil {
			t.Fatalf("offered on a d20: %+v", c.PickOptions)
		}
	}
}

// Snickering Squirrel taps to increase any player's die by 1, once until it
// untaps.
func TestG8SnickeringSquirrelIncreasesAnOpponentsRoll(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me, them := g.Seats[0], g.Seats[1]
	sq := effectstest.PushCatalogPermanent(g, me.ID, "Snickering Squirrel", "Creature — Squirrel Advisor", g8Snickering, false)
	from := len(g.Events)
	g8Roll(t, g, them.ID, 6, 1)
	c := g8ModifyPrompt(g)
	if c == nil || c.Chooser != me.ID || len(c.PickOptions) != 2 {
		t.Fatalf("prompt %+v, want the squirrel's controller offered one increase", c)
	}
	g8Answer(t, g, c, 1)
	if c := g8ModifyPrompt(g); c != nil {
		t.Fatalf("offered again once tapped: %+v", c.PickOptions)
	}
	ev := g8RollEvents(g, from)
	if len(ev) != 1 || ev[0].Actor != them.ID || ev[0].Modifier != 1 || ev[0].RollResult() != ev[0].Amount+1 {
		t.Fatalf("announced %+v, want the opponent's die with +1", ev)
	}
	if c, ok := effects.BattlefieldCardForEffect(g, sq); !ok || !c.Tapped {
		t.Error("Snickering Squirrel was not tapped")
	}
}

// Wall of Fortune taps an untapped Wall to have a player reroll; with one Wall
// it is offered once.
func TestG8WallOfFortuneRerollsAnyPlayersDie(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me, them := g.Seats[0], g.Seats[1]
	wall := effectstest.PushCatalogPermanent(g, me.ID, "Wall of Fortune", "Artifact Creature — Wall", g8WallFortune, false)
	g8Roll(t, g, them.ID, 20, 1)
	c := g8ModifyPrompt(g)
	if c == nil || c.Chooser != me.ID || len(c.PickOptions) != 2 || !strings.Contains(c.PickOptions[1].Label, "reroll") {
		t.Fatalf("prompt %+v, want a reroll of the opponent's die", c)
	}
	g8Answer(t, g, c, 1)
	if c := g8ModifyPrompt(g); c != nil {
		t.Fatalf("offered with no untapped Wall: %+v", c.PickOptions)
	}
	if c, ok := effects.BattlefieldCardForEffect(g, wall); !ok || !c.Tapped {
		t.Error("the Wall was not tapped")
	}
	if spec, _ := effects.Lookup(g8WallFortune); len(spec.PrintedKeywords) != 1 || spec.PrintedKeywords[0] != "defender" {
		t.Errorf("keywords %v, want defender", spec.PrintedKeywords)
	}
}

// Monitor Monitor pays {1} once each turn to reroll the dice its controller
// chooses together, and not an opponent's.
func TestG8MonitorMonitorRerollsSeveralDiceOncePerTurn(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me, them := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Monitor Monitor", "Creature — Human Employee", g8Monitor, false)
	g.WithWriteLock(func() { me.ManaPool.AddMana(game.ManaToken{Color: "C"}, game.ManaToken{Color: "C"}) })
	g8Roll(t, g, them.ID, 6, 2)
	if c := g8ModifyPrompt(g); c != nil {
		t.Fatalf("offered on an opponent's dice: %+v", c.PickOptions)
	}
	g8Roll(t, g, me.ID, 6, 2)
	c := g8ModifyPrompt(g)
	if c == nil || len(c.PickOptions) != 3 || c.PickOptions[1].ManaCost != "{1}" {
		t.Fatalf("prompt %+v, want one {1} option per die", c)
	}
	g8Answer(t, g, c, 1)
	c = g8ModifyPrompt(g)
	if c == nil || c.PickThen != "dice/modify-more" || len(c.PickOptions) != 2 {
		t.Fatalf("prompt %+v, want the second die offered with the first", c)
	}
	g8Answer(t, g, c, 1)
	if c := g8ModifyPrompt(g); c != nil {
		t.Fatalf("offered again this turn: %+v", c.PickOptions)
	}
	if me.ManaPool.Total() != 1 {
		t.Fatalf("pool %d, want one {1} spent", me.ManaPool.Total())
	}
	g8Roll(t, g, me.ID, 6, 1)
	if c := g8ModifyPrompt(g); c != nil {
		t.Fatalf("a second use this turn: %+v", c.PickOptions)
	}
}

// Night Shift of the Living Dead pays 1 life to move a die by 1 once each
// turn, and a die made a 6 makes a Zombie Employee.
func TestG8NightShiftMakesASixAndAZombieEmployee(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Night Shift of the Living Dead", "Enchantment", g8NightShift, false)
	life := me.Life
	for i := 0; i < 60; i++ {
		c := (*game.PendingChoice)(nil)
		g8Roll(t, g, me.ID, 6, 1)
		c = g8ModifyPrompt(g)
		if c == nil {
			t.Fatal("not offered on its controller's d6")
		}
		if len(c.PickOptions) != 3 || c.PickOptions[1].LifeCost != 1 {
			t.Fatalf("offers %+v, want increase and decrease for 1 life", c.PickOptions)
		}
		if !strings.HasSuffix(c.PickOptions[1].Label, "to 6") {
			g8Answer(t, g, c, 0)
			effectstest.PassPriorityAroundTable(t, g)
			continue
		}
		before := zombieEmployees(g, me.ID)
		g8Answer(t, g, c, 1)
		effectstest.PassPriorityAroundTable(t, g)
		if me.Life != life-1 {
			t.Fatalf("life %d, want %d", me.Life, life-1)
		}
		if got := zombieEmployees(g, me.ID); got != before+1 {
			t.Fatalf("%d Zombie Employees, want %d", got, before+1)
		}
		g8Roll(t, g, me.ID, 6, 1)
		if c := g8ModifyPrompt(g); c != nil {
			t.Fatalf("offered twice in a turn: %+v", c.PickOptions)
		}
		return
	}
	t.Fatal("sixty d6 and no 5")
}

func zombieEmployees(g *game.Game, controller uuid.UUID) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == controller && c.IsToken() && c.Name == "Zombie Employee" && c.Power == 2 && c.Toughness == 2 && c.HasColor("B") {
			n++
		}
	}
	return n
}

// Xenosquirrels enters with two +1/+1 counters and spends one per change.
func TestG8XenosquirrelsSpendsCounters(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	id := effectstest.CastAndResolveCreature(t, g, "Xenosquirrels", "Creature — Alien Squirrel", g8Xenosquirrel)
	if c, ok := effects.BattlefieldCardForEffect(g, id); !ok || c.Counters[game.CounterPlusOne] != 2 {
		t.Fatalf("entered with %v, want two +1/+1 counters", c.Counters)
	}
	from := len(g.Events)
	g8Roll(t, g, me.ID, 20, 1)
	for k := 0; k < 2; k++ {
		c := g8ModifyPrompt(g)
		if c == nil || len(c.PickOptions) != 3 {
			t.Fatalf("use %d: prompt %+v, want increase and decrease", k, c)
		}
		g8Answer(t, g, c, 2)
	}
	if c := g8ModifyPrompt(g); c != nil {
		t.Fatalf("offered with no counter left: %+v", c.PickOptions)
	}
	ev := g8RollEvents(g, from)
	if len(ev) != 1 || ev[0].Modifier != -2 {
		t.Fatalf("announced %+v, want -2", ev)
	}
}

const g8DropTower = "54c4fd18-adf5-408b-a529-019ebc24ca8d"

// Drop Tower: the visit gives flying until any player rolls a 1, or until
// end of turn.
func TestG8DropTowerFlyingEndsOnAnyPlayersOne(t *testing.T) {
	if spec, ok := effects.Lookup(g8DropTower); !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("Drop Tower is not registered Full: %+v", spec)
	}
	g := effectstest.InMainPhase(t)
	me, them := g.Seats[0], g.Seats[1]
	bear := effectstest.PushVanillaCreature(g, them.ID, "Their Bear", 2, 2)
	effectstest.PushAttraction(g, me.ID, "Drop Tower", g8DropTower, effectstest.EveryNumber...)
	effectstest.RollToVisit(t, g, me.ID)
	effectstest.FrSettle(t, g, effectstest.FrCard(bear))
	if !effectstest.HasKeywordOf(g, bear, "flying") {
		t.Fatal("the target did not gain flying")
	}
	ended := false
	for i := 0; i < 200 && !ended; i++ {
		from := len(g.Events)
		g8Roll(t, g, them.ID, 6, 1)
		one := false
		for _, ev := range g8RollEvents(g, from) {
			one = one || ev.RollResult() == 1
		}
		flying := effectstest.HasKeywordOf(g, bear, "flying")
		if one == flying {
			t.Fatalf("rolled a 1: %v, still flying: %v", one, flying)
		}
		ended = one
	}
	if !ended {
		t.Fatal("two hundred d6 and no 1")
	}
}

// With no 1 rolled, the flying ends with the turn.
func TestG8DropTowerFlyingEndsWithTheTurn(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	effectstest.PushAttraction(g, me.ID, "Drop Tower", g8DropTower, effectstest.EveryNumber...)
	effectstest.RollToVisit(t, g, me.ID)
	effectstest.FrSettle(t, g, effectstest.FrCard(bear))
	if !effectstest.HasKeywordOf(g, bear, "flying") {
		t.Fatal("the target did not gain flying")
	}
	effectstest.EndTurn(t, g)
	if effectstest.HasKeywordOf(g, bear, "flying") {
		t.Error("the flying outlived the turn")
	}
}
