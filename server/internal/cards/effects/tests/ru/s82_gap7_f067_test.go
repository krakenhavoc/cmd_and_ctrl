package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f067_test.go — Unknown Event, S82 gap7 batch f067 (#6479).

const (
	f067Pulse     = "fe10bf1d-eead-49fc-9a00-ef938fa0da2a"
	f067RedPriest = "11bc7014-68d3-46e3-97cb-1f1b475e53af"
	f067Raccoon   = "e4811593-e061-46b0-b9fe-8a7c239cfabc"
	f067RedTithe  = "37b8c991-2a8c-4ef7-bdcd-f049dd45a17a"
	f067Primetime = "714ebb3d-303e-4f4b-b219-96a2b7d6b751"
	f067Rankle    = "6ffe8059-5506-4df4-9836-6cb507926a55"
	f067ProudPar  = "56b032f7-27d7-4bc9-9cdd-9824c9dbacf5"
	f067RatOfGod  = "05bebb63-0e3a-42c2-a5c1-6a3f7d60dd5e"
)

func TestF067EveryBuiltCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f067Pulse: "Pulse of the Hunter Maze", f067RedPriest: "Red Priest of Yawgmoth", f067Raccoon: "Raccoon",
		f067RedTithe: "Red Smothering Tithe", f067Primetime: "Primetime Suspect", f067Rankle: "Rankle, Master of Pranksters",
		f067ProudPar: "Proud Parent", f067RatOfGod: "Rat of God",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered=%v name=%q completeness=%s caveats=%v", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func f067Cast(t *testing.T, g *game.Game, p *game.Player, c game.Card, params game.CastSpellParams) uuid.UUID {
	t.Helper()
	c.InstanceID = uuid.New()
	c.Owner, c.Controller = p.ID, p.ID
	g.WithWriteLock(func() { p.Hand.PushTop(c) })
	if err := g.CastSpell(p.ID, c.InstanceID, params); err != nil {
		t.Fatalf("cast %s: %v", c.Name, err)
	}
	return c.InstanceID
}

func TestF067PulseGivesPoisonAndReturnsOnlyWhenYouLead(t *testing.T) {
	for _, tc := range []struct {
		myPoison, theirPoison int
		returns               bool
	}{{0, 0, false}, {3, 1, true}, {2, 2, false}} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.AdvanceToMain(t, g)
		_ = g.AddPlayerCounter(me.ID, game.CounterPoison, tc.myPoison)
		_ = g.AddPlayerCounter(opp.ID, game.CounterPoison, tc.theirPoison)
		effectstest.B10AddMana(me, "G", "G", "G")
		id := f067Cast(t, g, me, game.Card{Name: "Pulse of the Hunter Maze", TypeLine: "Instant", ManaCost: "{1}{G}{G}", OracleID: f067Pulse},
			game.CastSpellParams{Strict: true, Targets: effectstest.PlayerRefs(opp.ID)})
		effectstest.PassPriorityAroundTable(t, g)
		if got := opp.Counters[game.CounterPoison]; got != tc.theirPoison+1 {
			t.Errorf("%+v: opponent has %d poison, want %d", tc, got, tc.theirPoison+1)
		}
		inHand := effectstest.B12ZoneOf(g, id) == game.ZoneHand
		if inHand != tc.returns {
			t.Errorf("%+v: returned to hand = %v", tc, inHand)
		}
	}
}

func TestF067PulseRefusesYourOwnPlayerAsTheTarget(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.B10AddMana(me, "G", "G", "G")
	c := game.Card{InstanceID: uuid.New(), Name: "Pulse of the Hunter Maze", TypeLine: "Instant", ManaCost: "{1}{G}{G}", OracleID: f067Pulse, Owner: me.ID, Controller: me.ID}
	g.WithWriteLock(func() { me.Hand.PushTop(c) })
	if err := g.CastSpell(me.ID, c.InstanceID, game.CastSpellParams{Strict: true, Targets: effectstest.PlayerRefs(me.ID)}); err == nil {
		t.Error("the spell targeted its own controller")
	}
}

func TestF067RedPriestAddsRedEqualToTheArtifactsManaValue(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	priest := effectstest.B12Push(g, me.ID, "Red Priest of Yawgmoth", "Artifact Creature — Phyrexian Cleric", f067RedPriest, 1, 2)
	rock := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Big Rock", TypeLine: "Artifact", ManaCost: "{3}", Owner: me.ID, Controller: me.ID})
	effectstest.ActivateManaFor(t, g, me.ID, priest, 0, game.ManaAbilityParams{SacrificeIDs: []uuid.UUID{rock}})
	if got := me.ManaPool.CountColor("R"); got != 3 {
		t.Errorf("%d red mana, want 3", got)
	}
}

func TestF067RaccoonForagesOnYourTurnOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	coon := effectstest.B12Push(g, me.ID, "Raccoon", "Creature — Raccoon", f067Raccoon, 1, 2)
	var ids []uuid.UUID
	g.WithWriteLock(func() {
		for i := 0; i < 3; i++ {
			c := game.Card{InstanceID: uuid.New(), Name: "Filler", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID}
			me.Graveyard.PushTop(c)
			ids = append(ids, c.InstanceID)
		}
	})
	branch := 0
	if err := g.ActivateCatalogAbility(me.ID, coon, 0, game.ActivateAbilityParams{Strict: true, CostBranch: &branch, ExileIDs: ids}); err != nil {
		t.Fatalf("forage on my turn: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Graveyard.Size() != 0 {
		t.Errorf("graveyard has %d cards left, want 0 (three were exiled)", me.Graveyard.Size())
	}
	// Not on another player's turn.
	g2 := effectstest.NewCatalogGame(t)
	opp := g2.Seats[1]
	effectstest.AdvanceToMain(t, g2)
	coon2 := effectstest.B12Push(g2, opp.ID, "Raccoon", "Creature — Raccoon", f067Raccoon, 1, 2)
	var ids2 []uuid.UUID
	g2.WithWriteLock(func() {
		for i := 0; i < 3; i++ {
			c := game.Card{InstanceID: uuid.New(), Name: "Filler", TypeLine: "Sorcery", Owner: opp.ID, Controller: opp.ID}
			opp.Graveyard.PushTop(c)
			ids2 = append(ids2, c.InstanceID)
		}
	})
	if err := g2.ActivateCatalogAbility(opp.ID, coon2, 0, game.ActivateAbilityParams{Strict: true, CostBranch: &branch, ExileIDs: ids2}); err == nil {
		t.Error("foraged during another player's turn")
	}
}

func TestF067RedSmotheringTitheDamageOrTreasure(t *testing.T) {
	for _, takeDamage := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		drawer, owner := g.Seats[0], g.Seats[1]
		effectstest.PushPermanentForTest(g, owner.ID, "Red Smothering Tithe", f067RedTithe, "Enchantment")
		effectstest.AdvanceToMain(t, g)
		life := drawer.Life
		if err := g.DrawCard(drawer.ID); err != nil {
			t.Fatal(err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		ask := effectstest.LatestChoiceOfKind(g, game.PendingChoiceConfirm)
		if ask == nil || ask.Chooser != drawer.ID {
			t.Fatalf("no yes/no for the drawing player: %+v", g.PendingChoices)
		}
		if err := g.ResolveConfirm(ask.ID, drawer.ID, takeDamage); err != nil {
			t.Fatal(err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		treasures := effectstest.CountOnBattlefield(g, "Treasure", owner.ID)
		if takeDamage && (drawer.Life != life-2 || treasures != 0) {
			t.Errorf("damage chosen: life %d (was %d), %d Treasures; want -2 and none", drawer.Life, life, treasures)
		}
		if !takeDamage && (drawer.Life != life || treasures != 1) {
			t.Errorf("declined: life %d (was %d), %d Treasures; want unchanged and one", drawer.Life, life, treasures)
		}
	}
}

func TestF067PrimetimeSuspectSearchesOneLandOrTwoWhenSuspected(t *testing.T) {
	for _, suspected := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
		effectstest.B10AddMana(me, "G", "G")
		f067Cast(t, g, me, game.Card{Name: "Primetime Suspect", TypeLine: "Enchantment — Aura", ManaCost: "{1}{G}", OracleID: f067Primetime},
			game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(bear)})
		effectstest.PassPriorityAroundTable(t, g)
		if suspected {
			g.WithWriteLock(func() { g.SuspectForEffect(bear) })
		}
		var forests []uuid.UUID
		g.WithWriteLock(func() {
			me.Library.Cards = nil
			for i := 0; i < 3; i++ {
				c := game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID}
				me.Library.PushTop(c)
				forests = append(forests, c.InstanceID)
			}
		})
		effectstest.DeclareAttack(t, g, g.Seats[1].ID, bear)
		effectstest.PassPriorityAroundTable(t, g)
		want := 1
		if suspected {
			want = 2
		}
		if effectstest.SearchChoiceFor(g, me.ID) == nil {
			t.Fatalf("suspected=%v: no search prompt", suspected)
		}
		effectstest.AnswerSearchByID(t, g, me.ID, forests[:want]...)
		effectstest.PassPriorityAroundTable(t, g)
		n := effectstest.CountOnBattlefield(g, "Forest", me.ID)
		tapped := 0
		for _, c := range g.Battlefield.Cards {
			if c.Controller == me.ID && c.Name == "Forest" && c.Tapped {
				tapped++
			}
		}
		if n != want || tapped != want {
			t.Errorf("suspected=%v: %d Forests (%d tapped), want %d tapped", suspected, n, tapped, want)
		}
	}
}

func TestF067ProudParentGivesACommanderCreatureOffspringWithANonLegendaryToken(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.B12Push(g, me.ID, "Proud Parent", "Legendary Enchantment — Background", f067ProudPar, 0, 0)
	effectstest.B10AddMana(me, "G", "G", "G", "G")
	f067Cast(t, g, me, game.Card{Name: "Big Hero", TypeLine: "Legendary Creature — Human Hero", ManaCost: "{1}{G}", Power: 2, Toughness: 2, IsCommander: true},
		game.CastSpellParams{Strict: true, OptionalCosts: []int{0}})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	var token, card *game.Card
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Name != "Big Hero" {
			continue
		}
		if c.IsToken() {
			token = c
		} else {
			card = c
		}
	}
	if card == nil || token == nil {
		t.Fatalf("hero card=%v token=%v, want both", card != nil, token != nil)
	}
	if e := token.Effective(); e.Power != 1 || e.Toughness != 1 {
		t.Errorf("the token is %d/%d, want 1/1", e.Power, e.Toughness)
	}
	if token.IsLegendary() {
		t.Error("the token is legendary")
	}
	if !card.IsLegendary() {
		t.Error("the commander itself lost legendary")
	}
	// A creature that is not a commander gets no offspring.
	effectstest.B10AddMana(me, "G", "G", "G", "G")
	other := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: other, Name: "Plain Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	})
	if err := g.CastSpell(me.ID, other, game.CastSpellParams{Strict: true, OptionalCosts: []int{0}}); err == nil {
		t.Error("a creature that is not a commander paid offspring")
	}
}

func TestF067RatOfGodDestroysNonRatsAndEachPlayerAmassesRats(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirBear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	myRat := effectstest.B12Creature(g, me.ID, "Rat One", "Creature — Rat", 1, 1)
	effectstest.B12Creature(g, me.ID, "Rat Two", "Creature — Rat", 1, 1)
	theirRat := effectstest.B12Creature(g, opp.ID, "Their Rat", "Creature — Rat", 1, 1)
	effectstest.B10AddMana(me, "B", "B", "B", "B", "B")
	f067Cast(t, g, me, game.Card{Name: "Rat of God", TypeLine: "Kindred Sorcery — Rat", ManaCost: "{3}{B}{B}", OracleID: f067RatOfGod}, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bear) || g.Battlefield.Contains(theirBear) {
		t.Error("a non-Rat creature survived")
	}
	if !g.Battlefield.Contains(myRat) || !g.Battlefield.Contains(theirRat) {
		t.Error("a Rat was destroyed")
	}
	armyCounters := func(p uuid.UUID) int {
		n := 0
		for _, c := range g.Battlefield.Cards {
			if c.Controller == p && c.HasSubtypeWord("Army") {
				n += c.Counters[game.CounterPlusOne]
			}
		}
		return n
	}
	if got := armyCounters(me.ID); got != 2 {
		t.Errorf("my Army has %d counters, want 2 (two Rats)", got)
	}
	if got := armyCounters(opp.ID); got != 1 {
		t.Errorf("the opponent's Army has %d counters, want 1 (one Rat)", got)
	}
	if got := armyCounters(g.Seats[2].ID); got != 0 {
		t.Errorf("a player with no Rats amassed %d", got)
	}
}

func TestF067RankleGivesEveryPlayerTheSameRandomPrankster(t *testing.T) {
	prev := game.OutsideCollection
	prankster := func(name, typeLine, color string) game.Card {
		c := effectstest.DbCard(name, typeLine, "", color)
		c.Power, c.Toughness = 2, 2
		return c
	}
	game.OutsideCollection = effectstest.TestCollection{Cards: []game.Card{
		prankster("Glen Elendra Pranksters", "Creature — Faerie Wizard", "U"),
		prankster("Pyretic Prankster", "Creature — Devil", "R"),
		prankster("Spiteful Prankster", "Creature — Faerie Rogue", "B"),
	}}
	t.Cleanup(func() { game.OutsideCollection = prev })
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	rankle := effectstest.B12Push(g, me.ID, "Rankle, Master of Pranksters", "Legendary Creature — Faerie Rogue", f067Rankle, 3, 3)
	effectstest.DealCombatDamageToPlayer(g, rankle, opp.ID, 3)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	chosen := ""
	for _, name := range []string{"Glen Elendra Pranksters", "Pyretic Prankster", "Spiteful Prankster"} {
		for _, p := range g.Seats {
			if n := effectstest.CountOnBattlefield(g, name, p.ID); n > 0 {
				if chosen != "" && chosen != name {
					t.Fatalf("two different Pranksters were made: %s and %s", chosen, name)
				}
				chosen = name
				if n != 1 {
					t.Errorf("%s has %d copies of %s, want 1", p.Name, n, name)
				}
			}
		}
	}
	if chosen == "" {
		t.Fatal("no Prankster token was created")
	}
	for _, p := range g.Seats {
		if effectstest.CountOnBattlefield(g, chosen, p.ID) != 1 {
			t.Errorf("player %s did not get a %s token", p.Name, chosen)
		}
	}
}
