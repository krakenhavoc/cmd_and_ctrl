package testsru

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	gap7F267House   = "2d48f809-b229-4945-b106-b62ed8d6b19b"
	gap7F267Hosting = "78eacdce-347f-47fa-914a-71e73dac964f"
	gap7F267May     = "8954a62c-3d58-4cca-89a5-e8dd3f859743"
	gap7F267Knight  = "6a78b0bb-968c-42c5-b36e-09a8eab85963"
)

func gap7F267At(year int, month time.Month, day, hour int) func() {
	return game.SetWallClockNowForTest(func() time.Time { return time.Date(year, month, day, hour, 30, 0, 0, time.UTC) })
}

func TestGap7F267EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		gap7F267House:   "Elvish House Party",
		gap7F267Hosting: "Hosting Season",
		gap7F267May:     "May of the Machine",
		gap7F267Knight:  "The Knight of Weeks",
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

// --- Elvish House Party -------------------------------------------------------

func TestGap7F267ElvishHousePartyIsTheTwelveHourHour(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	id := effectstest.PushCatalogPermanent(g, me.ID, "Elvish House Party", "Creature — Elf Rogue", gap7F267House, false)
	for hour, want := range map[int]int{0: 12, 1: 1, 9: 9, 11: 11, 12: 12, 13: 1, 23: 11} {
		restore := gap7F267At(2027, time.March, 3, hour)
		g.BumpLayerVersionForTest()
		if p, tt := effectstest.EffectivePTOf(t, g, id); p != want || tt != want {
			t.Errorf("at %02d:30 it is %d/%d, want %d/%d", hour, p, tt, want, want)
		}
		restore()
	}
}

func TestGap7F267ElvishHousePartyFollowsTheClockWithNoGameEvent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	now := time.Date(2027, time.March, 3, 4, 30, 0, 0, time.UTC)
	defer game.SetWallClockNowForTest(func() time.Time { return now })()
	id := effectstest.PushCatalogPermanent(g, me.ID, "Elvish House Party", "Creature — Elf Rogue", gap7F267House, false)
	g.BumpLayerVersionForTest()
	if p, _ := effectstest.EffectivePTOf(t, g, id); p != 4 {
		t.Fatalf("at 04:30 power %d, want 4", p)
	}
	now = now.Add(time.Hour) // nothing happens in the game
	if p, tt := effectstest.EffectivePTOf(t, g, id); p != 5 || tt != 5 {
		t.Errorf("an hour later it is %d/%d, want 5/5", p, tt)
	}
}

// --- May of the Machine -------------------------------------------------------

func gap7F267MayCast(t *testing.T, g *game.Game, victim uuid.UUID) {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.D5681Spell(g, me, uuid.New(), "May of the Machine", "Sorcery", "", gap7F267May)
	var id uuid.UUID
	for _, c := range me.Hand.Cards {
		if c.OracleID == gap7F267May {
			id = c.InstanceID
		}
	}
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: effectstest.CardTarget(victim)}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

func TestGap7F267MayOfTheMachineDestroysAndScriesOnMay6(t *testing.T) {
	defer gap7F267At(2027, time.May, 6, 10)()
	g := effectstest.NewCatalogGame(t)
	me, opp, _ := effectstest.BlbB1Seats(g)
	for i := 0; i < 3; i++ {
		me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Filler", TypeLine: "Creature — Bear", Owner: me.ID, Controller: me.ID})
	}
	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Bear", 2, 2)
	gap7F267MayCast(t, g, victim)
	if !opp.Graveyard.Contains(victim) {
		t.Error("the target was not destroyed")
	}
	if c := effectstest.LatestChoiceOfKind(g, game.PendingChoiceScry); c == nil || len(c.ScryCards) != 1 {
		t.Fatalf("scry prompt %+v, want scry 1", c)
	}
}

func TestGap7F267MayOfTheMachineFatesealsOnMay7(t *testing.T) {
	defer gap7F267At(2027, time.May, 7, 10)()
	g := effectstest.NewCatalogGame(t)
	me, opp, _ := effectstest.BlbB1Seats(g)
	for i := 0; i < 3; i++ {
		opp.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Filler", TypeLine: "Creature — Bear", Owner: opp.ID, Controller: opp.ID})
	}
	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Bear", 2, 2)
	gap7F267MayCast(t, g, victim)
	if !opp.Graveyard.Contains(victim) {
		t.Error("the target was not destroyed")
	}
	if c := effectstest.LatestChoiceOfKind(g, game.PendingChoiceScry); c != nil {
		t.Error("a scry on May 7th")
	}
	if c := effectstest.LatestOptionPickFor(g, me.ID); c == nil {
		t.Error("no fateseal opponent prompt on May 7th")
	}
}

func TestGap7F267MayOfTheMachineIsJustADestroyOnAnyOtherDay(t *testing.T) {
	for _, day := range []time.Time{
		time.Date(2027, time.May, 5, 10, 0, 0, 0, time.UTC),
		time.Date(2027, time.June, 6, 10, 0, 0, 0, time.UTC),
		time.Date(2027, time.June, 7, 10, 0, 0, 0, time.UTC),
	} {
		restore := game.SetWallClockNowForTest(func() time.Time { return day })
		g := effectstest.NewCatalogGame(t)
		me, opp, _ := effectstest.BlbB1Seats(g)
		for i := 0; i < 3; i++ {
			me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Filler", TypeLine: "Creature — Bear", Owner: me.ID, Controller: me.ID})
		}
		victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Bear", 2, 2)
		gap7F267MayCast(t, g, victim)
		if !opp.Graveyard.Contains(victim) {
			t.Errorf("%v: the target was not destroyed", day)
		}
		if c := effectstest.LatestChoiceOfKind(g, game.PendingChoiceScry); c != nil {
			t.Errorf("%v: a scry", day)
		}
		if c := effectstest.LatestOptionPickFor(g, me.ID); c != nil {
			t.Errorf("%v: a fateseal", day)
		}
		restore()
	}
}

// --- The Knight of Weeks ------------------------------------------------------

func TestGap7F267KnightGrowsBySevensOfDayCounters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	id := effectstest.B12Push(g, me.ID, "The Knight of Weeks", "Legendary Creature — Human Knight", gap7F267Knight, 1, 1)
	for n, want := range map[int]int{0: 1, 6: 1, 7: 8, 13: 8, 14: 15, 21: 22} {
		g.WithWriteLock(func() {
			for i := range g.Battlefield.Cards {
				if g.Battlefield.Cards[i].InstanceID == id {
					g.Battlefield.Cards[i].Counters = map[string]int{"day": n}
				}
			}
		})
		g.BumpLayerVersionForTest()
		if p, tt := effectstest.EffectivePTOf(t, g, id); p != want || tt != want {
			t.Errorf("%d day counters: %d/%d, want %d/%d", n, p, tt, want, want)
		}
	}
}

func gap7F267DayCounters(g *game.Game, id uuid.UUID) int {
	n := 0
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID == id {
				n = c.Counters["day"]
			}
		}
	})
	return n
}

func TestGap7F267KnightGetsADayCounterAtYourBeginningOfCombat(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	id := effectstest.B12Push(g, me.ID, "The Knight of Weeks", "Legendary Creature — Human Knight", gap7F267Knight, 1, 1)
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	for i := 0; i < 3 && !effectstest.StackFullyEmpty(g); i++ {
		effectstest.PassPriorityAroundTable(t, g)
	}
	if n := gap7F267DayCounters(g, id); n != 1 {
		t.Errorf("%d day counters after my beginning of combat, want 1", n)
	}
}

func TestGap7F267KnightCountsOnlyYourOtherKnights(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	id := effectstest.B12Push(g, me.ID, "The Knight of Weeks", "Legendary Creature — Human Knight", gap7F267Knight, 1, 1)
	effectstest.AdvanceToMain(t, g)
	settle := func() {
		for i := 0; i < 3 && !effectstest.StackFullyEmpty(g); i++ {
			effectstest.PassPriorityAroundTable(t, g)
		}
	}
	for _, tc := range []struct {
		name, typeLine string
		owner          *game.Player
		want           int
	}{
		{"Bear", "Creature — Bear", me, 0},
		{"Their Knight", "Creature — Human Knight", opp, 0},
		{"My Knight", "Creature — Human Knight", me, 1},
	} {
		before := gap7F267DayCounters(g, id)
		effectstest.EnterCard(t, g, tc.owner.ID, game.Card{Name: tc.name, TypeLine: tc.typeLine, Power: 1, Toughness: 1})
		settle()
		if got := gap7F267DayCounters(g, id) - before; got != tc.want {
			t.Errorf("%s entering gave %d day counters, want %d", tc.name, got, tc.want)
		}
	}
}

// --- Hosting Season -----------------------------------------------------------

func gap7F267HostingTable(t *testing.T, g *game.Game) *game.Player {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.B12Push(g, me.ID, "Hosting Season", "Enchantment", gap7F267Hosting, 0, 0)
	return me
}

func gap7F267Settle(t *testing.T, g *game.Game) {
	t.Helper()
	for i := 0; i < 4 && !effectstest.StackFullyEmpty(g); i++ {
		effectstest.PassPriorityAroundTable(t, g)
	}
}

// gap7F267CastCommander casts a legendary creature flagged as me's commander from the hand and
// returns how many Commanders (permanents with that name) are on the battlefield afterwards, and
// how many of them are tokens.
func gap7F267CastCommander(t *testing.T, g *game.Game, me *game.Player) (all, tokens int, tokenLegendary bool) {
	t.Helper()
	effectstest.AdvanceToMain(t, g)
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{
			InstanceID: id, Name: "Test Commander", TypeLine: "Legendary Creature — Elf Druid",
			Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID, IsCommander: true,
		})
	})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast commander: %v", err)
	}
	gap7F267Settle(t, g)
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Name != "Test Commander" {
			continue
		}
		all++
		if c.IsToken() {
			tokens++
			tokenLegendary = c.IsLegendary()
		}
	}
	return all, tokens, tokenLegendary
}

func TestGap7F267HostingSeasonCopiesYourCommanderAsANonLegendaryToken(t *testing.T) {
	defer gap7F267At(2027, time.January, 5, 10)()
	g := effectstest.NewCatalogGame(t)
	me := gap7F267HostingTable(t, g)
	all, tokens, legendary := gap7F267CastCommander(t, g, me)
	// Both abilities apply, so the one token made is doubled: two tokens and the commander.
	if all != 3 || tokens != 2 {
		t.Errorf("%d Test Commanders, %d tokens; want 3 and 2 (the doubling applies on this date too)", all, tokens)
	}
	if legendary {
		t.Error("the token copy is legendary")
	}
}

func TestGap7F267HostingSeasonOnOctober25th2024OnlyCopies(t *testing.T) {
	defer gap7F267At(2024, time.October, 25, 10)()
	g := effectstest.NewCatalogGame(t)
	me := gap7F267HostingTable(t, g)
	all, tokens, legendary := gap7F267CastCommander(t, g, me)
	if all != 2 || tokens != 1 || legendary {
		t.Errorf("%d Test Commanders, %d tokens (legendary %v); want 2, 1, false", all, tokens, legendary)
	}
}

func TestGap7F267HostingSeasonOnOctober26th2024OnlyDoubles(t *testing.T) {
	for _, day := range []int{26, 27} {
		restore := gap7F267At(2024, time.October, day, 10)
		g := effectstest.NewCatalogGame(t)
		me := gap7F267HostingTable(t, g)
		all, tokens, _ := gap7F267CastCommander(t, g, me)
		if all != 1 || tokens != 0 {
			t.Errorf("October %d: %d Test Commanders, %d tokens; want the commander alone", day, all, tokens)
		}
		restore()
	}
}

func TestGap7F267HostingSeasonIgnoresAnOpponentsCommanderAndACommanderYouDoNotOwn(t *testing.T) {
	defer gap7F267At(2024, time.October, 25, 10)()
	g := effectstest.NewCatalogGame(t)
	me := gap7F267HostingTable(t, g)
	effectstest.AdvanceToMain(t, g)
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{
			InstanceID: id, Name: "Ordinary Elf", TypeLine: "Legendary Creature — Elf Druid",
			Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID,
		})
	})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatal(err)
	}
	gap7F267Settle(t, g)
	n := 0
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Name == "Ordinary Elf" {
			n++
		}
	}
	if n != 1 {
		t.Errorf("%d Ordinary Elves, want 1: a spell that is not your commander is not copied", n)
	}
}

func TestGap7F267HostingSeasonDoublesTokensAndPutsACounterOnEach(t *testing.T) {
	defer gap7F267At(2024, time.October, 26, 10)()
	g := effectstest.NewCatalogGame(t)
	me := gap7F267HostingTable(t, g)
	// The Keeper of Four Scythes makes four Scythe tokens as it enters: doubled to eight, each
	// with a +1/+1 counter.
	effectstest.AdvanceToMain(t, g)
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{
			InstanceID: id, Name: "The Keeper of Four Scythes", TypeLine: "Legendary Creature — Human Wizard",
			OracleID: "72020878-cc20-4cc4-8a74-225203e6a9df", Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID,
		})
	})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatal(err)
	}
	gap7F267Settle(t, g)
	scythes, counters := 0, 0
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Name == "Scythe" && c.IsToken() {
			scythes++
			counters += c.Counters[game.CounterPlusOne]
		}
	}
	if scythes != 8 || counters != 8 {
		t.Errorf("%d Scythes with %d +1/+1 counters in all, want 8 and 8", scythes, counters)
	}
}
