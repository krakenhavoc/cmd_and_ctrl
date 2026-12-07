package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam8_13_cards_test.go — S82 seam S8-13 (player affiliations), the
// cards of batch g025.

const (
	s8x13Reformist = "ac20e6be-0ccf-4dbb-94c6-30a2a2dbfe1b"
	s8x13GuildPack = "7003d471-6ae8-46fa-b0a1-6b238b59f44f"
)

var (
	s8x13Rivalry  = effectstest.PlaneFixture{Oracle: "f9bcc52c-7482-41aa-869c-ba488a710119", Name: "Strixhaven Rivalry", TypeLine: "Plane — Arcavios"}
	s8x13Golden   = effectstest.PlaneFixture{Oracle: "6c4efd0a-cb3f-4a07-b9d5-51056d0f2ec9", Name: "Goldengrave", TypeLine: "Plane — Tarkir"}
	s8x13Showdown = effectstest.PlaneFixture{Oracle: "17a5861d-db84-4b45-9ced-79ce590cbb72", Name: "Showdown of the Supers", TypeLine: "Plane — Earth"}
)

// s8x13Enter casts a catalog creature for free in the active player's main
// phase and resolves it.
func s8x13Enter(t *testing.T, g *game.Game, name, typeLine, oracle string, power, toughness int) uuid.UUID {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, OracleID: oracle,
		Power: power, Toughness: toughness, Owner: me.ID, Controller: me.ID})
	effectstest.AdvanceToMain(t, g)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("CastSpell %s: %v", name, err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	return id
}

// s8x13CastColored casts a vanilla spell of the given colours for free and
// returns it.
func s8x13CastColored(t *testing.T, g *game.Game, name string, colors ...string) uuid.UUID {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: "Sorcery", Colors: colors, Owner: me.ID, Controller: me.ID})
	effectstest.AdvanceToMain(t, g)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("CastSpell %s: %v", name, err)
	}
	return id
}

func s8x13Planeswalked(t *testing.T, g *game.Game, plane game.Card) {
	t.Helper()
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventPlaneswalkTo, Actor: plane.Controller, CardID: plane.InstanceID})
	})
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
}

func s8x13Chaos(t *testing.T, g *game.Game, roller uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventRollDie, Actor: roller, Sides: 6, PlanarFace: game.PlanarFaceChaos})
	})
	g.RunStateChecksForTest()
}

// s8x13Answer answers each player's option pick in turn order from the
// active player with the option at the given index.
func s8x13Answer(t *testing.T, g *game.Game, picks ...int) []uuid.UUID {
	t.Helper()
	order := effects.PlayersInTurnOrderFrom(g, g.Seats[g.Turn.ActiveSeat].ID)
	for i, p := range order {
		effectstest.AnswerOptionPick(t, g, p, picks[i])
	}
	return order
}

// Fioran Reformist gets rid of the monarchy as it enters and keeps anyone
// from becoming the monarch while it stays; once it leaves, players can
// become the monarch again.
func TestFioranReformistEndsTheMonarchyAndBarsIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	g.WithWriteLock(func() {
		if err := g.SetMonarchForEffect(opp.ID); err != nil {
			t.Fatal(err)
		}
	})
	ref := s8x13Enter(t, g, "Fioran Reformist", "Creature — Human Advisor", s8x13Reformist, 3, 3)
	effectstest.PassPriorityAroundTable(t, g) // the entry trigger
	if g.Monarch != uuid.Nil {
		t.Fatalf("the monarch is still %v", g.Monarch)
	}
	g.WithWriteLock(func() { _ = g.SetMonarchForEffect(me.ID) })
	if g.Monarch != uuid.Nil {
		t.Fatal("a player became the monarch under democracy")
	}
	effectstest.KillCreature(t, g, me.ID, ref)
	g.WithWriteLock(func() { _ = g.SetMonarchForEffect(me.ID) })
	if g.Monarch != me.ID {
		t.Error("democracy outlived the Reformist")
	}
}

// With no monarch, the entry trigger does not trigger.
func TestFioranReformistWithNoMonarchDoesNotTrigger(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	s8x13Enter(t, g, "Fioran Reformist", "Creature — Human Advisor", s8x13Reformist, 3, 3)
	if len(g.StackMeta) != 0 || len(g.PendingTriggers) != 0 {
		t.Errorf("a trigger went up with no monarch: %d on the stack, %d pending", len(g.StackMeta), len(g.PendingTriggers))
	}
}

// Democracy's end-step draw goes to the player whose end step it is, when
// they control strictly more creatures than every other player.
func TestFioranReformistDemocracyDrawsForTheLargestBoard(t *testing.T) {
	for _, tc := range []struct {
		name  string
		extra int
		draws bool
	}{{"more creatures", 1, true}, {"tied", 0, false}} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[g.Turn.ActiveSeat]
			opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
			s8x13Enter(t, g, "Fioran Reformist", "Creature — Human Advisor", s8x13Reformist, 3, 3)
			effectstest.PushVanillaCreature(g, opp.ID, "Opp Bear", 2, 2)
			for range tc.extra {
				effectstest.PushVanillaCreature(g, me.ID, "My Bear", 2, 2)
			}
			hand := len(me.Hand.Cards)
			effectstest.AdvanceTo(t, g, game.StepEnd)
			effectstest.PassPriorityAroundTable(t, g)
			if got := len(me.Hand.Cards) - hand; (got == 1) != tc.draws {
				t.Errorf("drew %d, want draw=%v", got, tc.draws)
			}
		})
	}
}

// The Roaming Guild Pack joins the guild of a two-colour spell, puts two
// counters on itself when it leaves another guild, and its upkeep trigger
// does the guild's two colours' instructions.
func TestTheRoamingGuildPackJoinsGuildsAndRewardsThem(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	pack := s8x13Enter(t, g, "The Roaming Guild Pack", "Legendary Creature — Human", s8x13GuildPack, 2, 2)
	if c := effectstest.LayeredCard(t, g, pack); len(c.EffectiveColors()) != 5 {
		t.Errorf("the Pack is %v, want all colors", c.EffectiveColors())
	}
	s8x13CastColored(t, g, "Azorius Charm", "W", "U")
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if got := g.GuildForEffect(me.ID); got != "WU" {
		t.Fatalf("guild %q, want WU", got)
	}
	if c, _ := effectstest.BattlefieldCard(g, pack); c.Counters[game.CounterPlusOne] != 0 {
		t.Error("joining a first guild put counters on the Pack")
	}
	s8x13CastColored(t, g, "Rakdos Charm", "B", "R")
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if got := g.GuildForEffect(me.ID); got != "BR" {
		t.Fatalf("guild %q, want BR", got)
	}
	if c, _ := effectstest.BattlefieldCard(g, pack); c.Counters[game.CounterPlusOne] != 2 {
		t.Errorf("leaving a guild put %d counters on the Pack, want 2", c.Counters[game.CounterPlusOne])
	}
	// A mono-coloured spell does not trigger.
	s8x13CastColored(t, g, "Shock", "R")
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.LatestConfirmFor(g, me.ID); c != nil {
		t.Error("a one-colour spell offered a guild")
	}
	// The Rakdos upkeep: each opponent loses 2 life and a Goblin.
	lives := map[uuid.UUID]int{}
	for _, p := range g.Seats {
		lives[p.ID] = p.Life
	}
	for effectstest.ToNextUpkeep(t, g).ID != me.ID {
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range g.Seats {
		want := lives[p.ID] - 2
		if p.ID == me.ID {
			want = lives[p.ID]
		}
		if p.Life != want {
			t.Errorf("seat %s life %d, want %d", p.Name, p.Life, want)
		}
	}
	if n, _ := effectstest.CountTokensNamed(g, me.ID, "Goblin"); n != 1 {
		t.Errorf("%d Goblins, want 1", n)
	}
}

// Strixhaven Rivalry enrolls each player in a college in the open; a spell
// sharing a colour with the planar controller's college puts a +1/+1 counter
// on up to one target creature; chaos doubles the counters on its targets.
func TestStrixhavenRivalryEnrollsAndRewardsTheCollege(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, s8x13Rivalry)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	s8x13Planeswalked(t, g, plane)
	order := s8x13Answer(t, g, 0, 1, 2, 3) // Lorehold, Prismari, Quandrix, Silverquill
	effectstest.PassPriorityAroundTable(t, g)
	for i, want := range []string{"Lorehold", "Prismari", "Quandrix", "Silverquill"} {
		if got := g.PlaneAffiliationForEffect(order[i], game.AffiliationCollege); got != want {
			t.Errorf("player %d college %q, want %q", i, got, want)
		}
	}
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	s8x13CastColored(t, g, "Lava Spike", "R")
	effectstest.AnswerPickTarget(t, g, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if c, _ := effectstest.BattlefieldCard(g, bear); c.Counters[game.CounterPlusOne] != 1 {
		t.Fatalf("the bear has %d +1/+1 counters, want 1", c.Counters[game.CounterPlusOne])
	}
	s8x13CastColored(t, g, "Divination", "U")
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoicePickTarget {
			t.Error("a spell that shares no colour with Lorehold triggered")
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	s8x13Chaos(t, g, me.ID)
	effectstest.AnswerPickTarget(t, g, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if c, _ := effectstest.BattlefieldCard(g, bear); c.Counters[game.CounterPlusOne] != 2 {
		t.Errorf("after chaos the bear has %d +1/+1 counters, want 2", c.Counters[game.CounterPlusOne])
	}
}

// Goldengrave's secret clans: attacking a player not in the planar
// controller's clan pumps the creatures attacking them; chaos draws for the
// clan.
func TestGoldengraveClansPumpAttacksAndDrawOnChaos(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, s8x13Golden)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	s8x13Planeswalked(t, g, plane)
	order := s8x13Answer(t, g, 0, 0, 1, 2) // me Abzan, next Abzan, then Jeskai, Sultai
	effectstest.PassPriorityAroundTable(t, g)
	if got := g.PlaneAffiliationForEffect(order[1], game.AffiliationClan); got != "Abzan" {
		t.Fatalf("clan %q, want Abzan", got)
	}
	friend, foe := order[1], order[2]
	hands := map[uuid.UUID]int{}
	for _, p := range g.Seats {
		hands[p.ID] = len(p.Hand.Cards)
	}
	s8x13Chaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range g.Seats {
		want := hands[p.ID]
		if p.ID == me.ID || p.ID == friend {
			want += 2
		}
		if len(p.Hand.Cards) != want {
			t.Errorf("seat %s hand %d, want %d", p.Name, len(p.Hand.Cards), want)
		}
	}
	a := effectstest.PushVanillaCreature(g, me.ID, "Attacker A", 2, 2)
	b := effectstest.PushVanillaCreature(g, me.ID, "Attacker B", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(a, foe); err != nil {
		t.Fatal(err)
	}
	if err := g.DeclareAttacker(b, friend); err != nil {
		t.Fatal(err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := effectstest.MkmMPPT(t, g, a); p != 4 {
		t.Errorf("the creature attacking a player outside the clan has power %d, want 4", p)
	}
	if p, _ := effectstest.MkmMPPT(t, g, b); p != 2 {
		t.Errorf("the creature attacking a clan-mate has power %d, want 2", p)
	}
}

// Showdown of the Supers: a Super Hero's creature attacking a Super Villain
// gets +2/+0 and first strike; a Super Villain's crime costs each Super Hero
// 2 life.
func TestShowdownOfTheSupersHeroesAndVillains(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, s8x13Showdown)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	s8x13Planeswalked(t, g, plane)
	order := s8x13Answer(t, g, 0, 1, 0, 1) // hero, villain, hero, villain
	effectstest.PassPriorityAroundTable(t, g)
	villain, otherHero := order[1], order[2]
	if got := g.PlaneAffiliationForEffect(villain, game.AffiliationSuper); got != effects.SuperVillain {
		t.Fatalf("role %q, want Super Villain", got)
	}
	a := effectstest.PushVanillaCreature(g, me.ID, "Hero Bear", 2, 2)
	b := effectstest.PushVanillaCreature(g, me.ID, "Other Bear", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(a, villain); err != nil {
		t.Fatal(err)
	}
	if err := g.DeclareAttacker(b, otherHero); err != nil {
		t.Fatal(err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := effectstest.MkmMPPT(t, g, a); p != 4 {
		t.Errorf("the hero's creature attacking a villain has power %d, want 4", p)
	}
	if !effectstest.HasEffectiveKeyword(t, g, a, "first strike") {
		t.Error("it did not gain first strike")
	}
	if p, _ := effectstest.MkmMPPT(t, g, b); p != 2 {
		t.Errorf("a creature attacking a hero has power %d, want 2", p)
	}
	// A crime by a Super Villain.
	lives := map[uuid.UUID]int{}
	for _, p := range g.Seats {
		lives[p.ID] = p.Life
	}
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventBecomesTarget, Actor: villain, CrimeCommitted: true, Target: me.ID})
	})
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range g.Seats {
		want := lives[p.ID]
		if g.PlaneAffiliationForEffect(p.ID, game.AffiliationSuper) == effects.SuperHero {
			want -= 2
		}
		if p.Life != want {
			t.Errorf("seat %s life %d, want %d", p.Name, p.Life, want)
		}
	}
}
