package teststo

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_combat_hits_8742_test.go — #8742, the rows that act
// on the board or on life totals: Mist-Syndicate Naga, Cazur, Hydra
// Omnivore, Hellkite Tyrant, Mari and Shredder. Each was a closure, so any
// batch with one asked for an order.

// t8742Hit is a creature of mine that deals combat damage to a player, or
// with to < 0 one that only stands there.
type t8742Hit struct {
	name, typeLine string
	power          int
	to             int
}

var (
	t8742Naga     = t8742Hit{"Mist-Syndicate Naga", "Creature — Snake Ninja", 3, 1}
	t8742Cazur    = t8742Hit{"Cazur, Ruthless Stalker", "Legendary Creature — Human Warrior", 3, -1}
	t8742Hydra    = t8742Hit{"Hydra Omnivore", "Creature — Hydra", 8, 1}
	t8742Tyrant   = t8742Hit{"Hellkite Tyrant", "Creature — Dragon", 6, 1}
	t8742Mari     = t8742Hit{"Mari, the Killing Quill", "Legendary Creature — Vampire Assassin", 3, 1}
	t8742Shredder = t8742Hit{"Shredder, Shadow Master", "Legendary Creature — Human Ninja", 5, 1}
	t8742Slasher  = t8742Hit{"Unstoppable Slasher", "Creature — Zombie Assassin", 2, 1}
	t8742Bandit   = t8742Hit{"Prosperous Thief", "Creature — Human Ninja", 3, 1}
	t8742Fighter  = t8742Hit{"Professional Face-Breaker", "Creature — Human Warrior", 2, 1}
	t8742Bear     = t8742Hit{"", "Creature — Bear", 2, 1}
	t8742Infil    = t8742Hit{"Ingenious Infiltrator", "Creature — Vedalken Ninja", 2, 1}
)

func (h t8742Hit) at(seat int) t8742Hit { h.to = seat; return h }

type t8742Board func(g *game.Game)

// t8742Run has every creature of hits connect in one combat damage step and
// runs the stack out, answering an order as offered or reversed and every
// "you may" yes. It returns the order prompts seen, the first one's
// sentence, and the end of the game as a comparable string.
func t8742Run(t *testing.T, mode game.TriggerOrderMode, reversed bool, board t8742Board, hits ...t8742Hit) (int, string, string) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	names := map[uuid.UUID]string{}
	for i, p := range g.Seats {
		p.TriggerOrder = mode
		names[p.ID] = fmt.Sprintf("P%d", i)
		effectstest.AuraSeedLibrary(p, 10)
	}
	ids := make([]uuid.UUID, len(hits))
	for i, h := range hits {
		oracle := ""
		if h.name != "" {
			if oracle = effectstest.OracleByName(h.name); oracle == "" {
				t.Fatalf("%s is not in the catalog", h.name)
			}
		}
		ids[i] = effectstest.B21Push(g, me.ID, h.name, h.typeLine, oracle, h.power, 6)
	}
	if board != nil {
		board(g)
	}
	g.WithWriteLock(func() {
		for i, h := range hits {
			if h.to >= 0 {
				g.EmitEvent(game.Event{Kind: game.EventDealDamage, Source: ids[i], Actor: me.ID, Target: g.Seats[h.to].ID, Amount: h.power, Combat: true})
			}
		}
	})
	asked, why := 0, ""
	for i := 0; ; i++ {
		if i > 200 {
			t.Fatal("the stack never settled")
		}
		if len(g.PendingChoices) > 0 {
			c := g.PendingChoices[0]
			var err error
			switch c.Kind {
			case game.PendingChoiceTriggerOrder:
				if asked++; asked == 1 {
					why = c.TriggerOrderWhy
				}
				order := slices.Clone(c.TriggerOrderIDs)
				if reversed {
					slices.Reverse(order)
				}
				err = g.ResolveTriggerOrder(c.ID, c.Chooser, order)
			case game.PendingChoiceTriggerPrompt:
				err = g.ResolveTriggerPrompt(c.ID, c.Chooser, true)
			default:
				t.Fatalf("an unexpected %s prompt", c.Kind)
			}
			if err != nil {
				t.Fatal(err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			break
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	var out []string
	g.ReadSnapshot(func() {
		for _, z := range []*game.Zone{g.Battlefield, g.Exile} {
			for i := range z.Cards {
				c := &z.Cards[i]
				out = append(out, fmt.Sprintf("%s %s under %s %d/%d %v token=%v", z.Kind, c.Name, names[c.Controller], c.CurrentPower(), c.CurrentToughness(), c.Counters, c.IsToken()))
			}
		}
	})
	sort.Strings(out)
	for i, p := range g.Seats {
		out = append(out, fmt.Sprintf("P%d life %d hand %d out %v", i, p.Life, len(p.Hand.Cards), p.Eliminated))
	}
	return asked, why, strings.Join(out, "\n")
}

// t8742Artifacts gives each named seat a Treasure-like relic and a plain
// artifact creature.
func t8742Artifacts(seats ...int) t8742Board {
	return func(g *game.Game) {
		for _, s := range seats {
			effectstest.PushCatalogPermanent(g, g.Seats[s].ID, fmt.Sprintf("Relic %d", s), "Artifact", "", false)
			effectstest.PushCatalogPermanent(g, g.Seats[s].ID, fmt.Sprintf("Golem %d", s), "Artifact Creature — Golem", "", false)
		}
	}
}

// t8742Marked puts n cards of seat 1's in exile with a hit counter.
func t8742Marked(n int) t8742Board {
	return func(g *game.Game) {
		p := g.Seats[1]
		for i := 0; i < n; i++ {
			g.Exile.Cards = append(g.Exile.Cards, game.Card{InstanceID: uuid.New(), Name: "Marked", TypeLine: "Creature — Bear",
				Owner: p.ID, Controller: p.ID, Counters: map[string]int{"hit": 1}})
		}
	}
}

// t8742Perm gives a seat one catalog permanent.
func t8742Perm(seat int, name, typeLine string) t8742Board {
	return func(g *game.Game) {
		effectstest.PushCatalogPermanent(g, g.Seats[seat].ID, name, typeLine, effectstest.OracleByName(name), false)
	}
}

func t8742And(bs ...t8742Board) t8742Board {
	return func(g *game.Game) {
		for _, b := range bs {
			b(g)
		}
	}
}

func TestCombatHitRowsDeclareFootprints(t *testing.T) {
	parallelUnlessRace(t)
	for _, c := range []struct {
		name string
		row  int
		want []game.FootprintKind
	}{
		{"Mist-Syndicate Naga", 0, []game.FootprintKind{game.FootprintCreateTokenCopyOfSource}},
		{"Giant Adephage", 0, []game.FootprintKind{game.FootprintCreateTokenCopyOfSource}},
		{"Cazur, Ruthless Stalker", 1, []game.FootprintKind{game.FootprintCounterOnDamager}},
		{"Hydra Omnivore", 0, []game.FootprintKind{game.FootprintDamageOtherOpponents}},
		{"Grenzo's Ruffians", 0, []game.FootprintKind{game.FootprintDamageOtherOpponents}},
		{"Hellkite Tyrant", 0, []game.FootprintKind{game.FootprintGainControlOfDamagedPlayersArtifacts}},
		{"Mari, the Killing Quill", 1, []game.FootprintKind{game.FootprintRemoveCounterFromDamagedPlayersExile, game.FootprintDraw, game.FootprintCreateToken}},
		{"Shredder, Shadow Master", 1, []game.FootprintKind{game.FootprintDamagedPlayerLosesHalfLife}},
		{"Unstoppable Slasher", 0, []game.FootprintKind{game.FootprintDamagedPlayerLosesHalfLife}},
	} {
		rows := game.CatalogTriggers(effectstest.OracleByName(c.name))
		if len(rows) <= c.row {
			t.Errorf("%s has %d rows, want row %d", c.name, len(rows), c.row)
			continue
		}
		var got []game.FootprintKind
		for _, s := range rows[c.row].Footprint {
			got = append(got, s.Kind)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s row %d declares %v, want %v", c.name, c.row, got, c.want)
		}
	}
}

// Batches whose order shows nothing: no prompt, and with every order asked
// for, both orders end the same game.
func TestCombatHitRowsDoNotAsk(t *testing.T) {
	parallelUnlessRace(t)
	for _, c := range []struct {
		name  string
		board t8742Board
		hits  []t8742Hit
		want  []string
	}{
		{"Naga beside a Treasure", nil, []t8742Hit{t8742Naga, t8742Bandit}, []string{"Mist-Syndicate Naga under P0 3/6 map[] token=true"}},
		{"two Nagas", nil, []t8742Hit{t8742Naga, t8742Naga.at(2)}, nil},
		// The copy watches combat damage, which no trigger deals.
		{"Naga beside Hydra Omnivore", nil, []t8742Hit{t8742Naga, t8742Hydra}, []string{"P2 life 32", "P3 life 32"}},
		{"Cazur beside a Treasure", nil, []t8742Hit{t8742Cazur, t8742Bear, t8742Fighter.at(1)}, []string{"under P0 3/7 map[+1/+1:1]"}},
		// Two +1/+1 counters on one creature add up in either order (#8709).
		{"Cazur beside the creature's own counter", nil, []t8742Hit{t8742Cazur, {"Slith Strider", "Creature — Slith", 2, 1}}, []string{"Slith Strider under P0 4/8 map[+1/+1:2]"}},
		{"Cazur, two creatures", nil, []t8742Hit{t8742Cazur, t8742Bear, t8742Bear.at(2)}, nil},
		{"Hydra Omnivore beside a draw", nil, []t8742Hit{t8742Hydra, t8742Infil}, []string{"P1 life 40", "P2 life 32"}},
		{"two Hydras", nil, []t8742Hit{t8742Hydra, t8742Hydra.at(2)}, []string{"P1 life 32", "P2 life 32", "P3 life 24"}},
		// The Treasure and the token copy are mine, not the player's hit.
		{"Hellkite Tyrant beside a Treasure", t8742Artifacts(0, 1, 2), []t8742Hit{t8742Tyrant, t8742Fighter}, []string{"Relic 1 under P0", "Golem 1 under P0", "Relic 2 under P2"}},
		{"Hellkite Tyrant beside Naga", t8742Artifacts(1), []t8742Hit{t8742Tyrant, t8742Naga}, nil},
		{"Hellkite Tyrant beside Hydra Omnivore", t8742Artifacts(1), []t8742Hit{t8742Tyrant, t8742Hydra}, nil},
		{"Hellkite Tyrant beside a draw", t8742Artifacts(1), []t8742Hit{t8742Tyrant, t8742Infil}, nil},
		// Nothing here can shrink a stolen Golem, so no death is watched.
		{"Hellkite Tyrant beside a Treasure, with a death watcher", t8742And(t8742Artifacts(1), t8742Perm(0, "Blood Artist", "Creature — Vampire")), []t8742Hit{t8742Tyrant, t8742Fighter}, nil},
		{"Mari beside a Treasure", t8742Marked(2), []t8742Hit{t8742Mari, t8742Fighter}, []string{"Marked under P1 0/0 map[] token", "Marked under P1 0/0 map[hit:1] token"}},
		{"Mari beside Naga", t8742Marked(1), []t8742Hit{t8742Mari, t8742Naga}, nil},
		{"Shredder beside a Treasure", nil, []t8742Hit{t8742Shredder, t8742Bandit}, []string{"P1 life 20"}},
		{"Shredder beside Naga", nil, []t8742Hit{t8742Shredder, t8742Naga}, []string{"P1 life 20"}},
		{"two halvings, two players", nil, []t8742Hit{t8742Shredder, t8742Slasher.at(2)}, []string{"P1 life 20", "P2 life 20"}},
		// Hydra Omnivore damages everyone but the player both hit.
		{"Shredder beside Hydra Omnivore, one player", nil, []t8742Hit{t8742Shredder, t8742Hydra}, []string{"P1 life 20", "P2 life 32"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			asked, why, end := t8742Run(t, game.TriggerOrderWhenItMatters, false, c.board, c.hits...)
			if asked != 0 {
				t.Errorf("asked %d times: %s", asked, why)
			}
			for _, w := range c.want {
				if !strings.Contains(end, w) {
					t.Errorf("no %q in the end state:\n%s", w, end)
				}
			}
			n, _, first := t8742Run(t, game.TriggerOrderAlways, false, c.board, c.hits...)
			if n == 0 {
				t.Fatal("asked every time, and still no order prompt: the batch is not what this test means")
			}
			_, _, second := t8742Run(t, game.TriggerOrderAlways, true, c.board, c.hits...)
			if first != second || first != end {
				t.Errorf("the orders differ:\n%s\n--- reversed\n%s\n--- not asked\n%s", first, second, end)
			}
		})
	}
}

// Batches that must still ask. differs marks the ones whose two orders end
// two games here; the others are kept asking on purpose.
func TestCombatHitRowsStillAsk(t *testing.T) {
	parallelUnlessRace(t)
	life := func(n int, seats ...int) t8742Board {
		return func(g *game.Game) {
			for _, s := range seats {
				g.Seats[s].Life = n
			}
		}
	}
	perm, both := t8742Perm, t8742And
	for _, c := range []struct {
		name    string
		board   t8742Board
		hits    []t8742Hit
		why     string
		differs bool
	}{
		{"Shredder and a Hydra that hit another player", nil, []t8742Hit{t8742Shredder, t8742Hydra.at(2)}, "counts a life total", true},
		{"two halvings of one player", nil, []t8742Hit{t8742Shredder, t8742Slasher}, "counts a life total", false},
		{"a Hydra that can eliminate an artifact's owner", both(t8742Artifacts(1), life(8, 1)), []t8742Hit{t8742Tyrant, t8742Hydra.at(2)}, "could leave the game", false},
		{"two Tyrants on one player", t8742Artifacts(1), []t8742Hit{t8742Tyrant, t8742Tyrant}, "", false},
		{"a legendary artifact", perm(1, "", "Legendary Artifact"), []t8742Hit{t8742Tyrant, t8742Fighter}, "can't yet compare Hellkite Tyrant", false},
		// Its trigger would watch for the player who took it.
		{"an artifact with a trigger", perm(1, "Ichor Wellspring", "Artifact"), []t8742Hit{t8742Tyrant, t8742Fighter}, "can't yet compare Hellkite Tyrant", false},
		{"an artifact with a static", perm(1, "Glorious Anthem", "Artifact"), []t8742Hit{t8742Tyrant, t8742Fighter}, "changes the rules", false},
		// A stolen creature that loses its lord can die of its damage.
		{"a lord and a death watcher", both(t8742Artifacts(1), perm(1, "Glorious Anthem", "Enchantment"), perm(0, "Blood Artist", "Creature — Vampire")),
			[]t8742Hit{t8742Tyrant, t8742Fighter}, "Blood Artist", false},
		{"every permanent an artifact", perm(1, "Mycosynth Lattice", "Artifact"), []t8742Hit{t8742Tyrant, t8742Fighter}, "", false},
		// A static that gives abilities could count my artifacts, and the
		// damage reads its source's abilities.
		{"a keyword static beside damage", both(t8742Artifacts(1), perm(0, "Mari, the Killing Quill", "Legendary Creature — Vampire Assassin")),
			[]t8742Hit{t8742Tyrant, t8742Hydra}, "Mari", false},
		{"Mari beside a draw", t8742Marked(2), []t8742Hit{t8742Mari, t8742Infil}, "\"you may\"", false},
		{"Mari twice beside a Treasure", t8742Marked(2), []t8742Hit{t8742Mari, {"", "Creature — Human Rogue", 2, 1}, t8742Fighter}, "\"you may\"", false},
		{"Cazur beside the Naga it grows", nil, []t8742Hit{t8742Cazur, t8742Naga}, "changes Mist-Syndicate Naga", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			asked, why, first := t8742Run(t, game.TriggerOrderWhenItMatters, false, c.board, c.hits...)
			if asked == 0 {
				t.Fatalf("no order prompt:\n%s", first)
			}
			if !strings.Contains(why, c.why) {
				t.Errorf("asked %q, want a sentence with %q", why, c.why)
			}
			_, _, second := t8742Run(t, game.TriggerOrderWhenItMatters, true, c.board, c.hits...)
			if c.differs != (first != second) {
				t.Errorf("differs = %v, want %v:\n%s\n--- reversed\n%s", first != second, c.differs, first, second)
			}
		})
	}
}

// The copy is of the Naga as it last existed (CR 608.2h): one destroyed
// with its trigger on the stack still leaves a token, with the trigger.
func TestNagaCopiesItselfFromTheGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	naga := effectstest.B21Push(g, me.ID, t8742Naga.name, t8742Naga.typeLine, effectstest.OracleByName(t8742Naga.name), 3, 1)
	effectstest.DealCombatDamageToPlayer(g, naga, g.Seats[1].ID, 3)
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(naga); err != nil {
			t.Fatal(err)
		}
	})
	effectstest.SettleWithoutPrompts(t, g)
	var tokens []game.Card
	for _, c := range g.Battlefield.Cards {
		if c.Name == t8742Naga.name {
			tokens = append(tokens, c)
		}
	}
	if len(tokens) != 1 || !tokens[0].IsToken() || tokens[0].Controller != me.ID || tokens[0].Power != 3 || tokens[0].Toughness != 1 {
		t.Fatalf("want one 3/1 Naga token of mine, got %+v", tokens)
	}
	if len(game.CatalogTriggers(tokens[0].OracleID)) != 1 {
		t.Error("the token has no combat-damage trigger")
	}
}
