package testsds

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CR 801.11 (#9490) for the shared count helpers: "If a spell or ability
// requires information from the game, it gets only information from
// within its controller's range of influence." Each family counts one
// matching permanent on every seat of a six-seat Emperor table. Seat 0
// is a general with range 1, so it sees its own and seats 1 and 5: three
// of the six. Off the variant every helper counts the whole table, as
// printed.

// countCase is one helper family: put dresses a permanent so the helper
// counts it, and count reads the helper as `viewer` would.
type countCase struct {
	name  string
	put   func(c *game.Card)
	count func(g *game.Game, viewer uuid.UUID) int
}

func countCases() []countCase {
	return []countCase{
		{
			name: "AvB27SwampsOnTheBattlefield (Swampbenders)",
			put:  func(c *game.Card) { c.TypeLine = "Basic Land — Swamp" },
			count: func(g *game.Game, v uuid.UUID) int {
				return effects.AvB27SwampsOnTheBattlefield(g, v, "Swamp")
			},
		},
		{
			name: "OldD053CountOnBattlefield (Thunder of Hooves, Unified Strike)",
			put:  func(c *game.Card) { c.TypeLine = "Creature — Beast" },
			count: func(g *game.Game, v uuid.UUID) int {
				return effects.OldD053CountOnBattlefield(g, v, "Beast")
			},
		},
		{
			name: "OldD037CreaturesOfTypeOnBattlefield (Vile Deacon)",
			put:  func(c *game.Card) { c.TypeLine = "Creature — Human Cleric" },
			count: func(g *game.Game, v uuid.UUID) int {
				deacon := uuid.New()
				g.Battlefield.PushTop(game.Card{
					InstanceID: deacon, Name: "Vile Deacon", TypeLine: "Creature — Human",
					Power: 2, Toughness: 2, Owner: v, Controller: v,
				})
				g.RecomputeLayersIfStaleLocked()
				return effects.OldD037CreaturesOfTypeOnBattlefield(g, deacon, "Cleric")
			},
		},
		{
			name: "FoodsOnTheBattlefield (Forbidden Peach Orchard)",
			put:  func(c *game.Card) { c.TypeLine = "Artifact — Food" },
			count: func(g *game.Game, v uuid.UUID) int {
				return effects.FoodsOnTheBattlefield(g, v)
			},
		},
		{
			name: "CountersOfKindAmongPermanents (Grachtengordel)",
			put: func(c *game.Card) {
				c.TypeLine = "Artifact — Vehicle"
				c.Counters = map[string]int{effects.FloodCounter: 1}
			},
			count: func(g *game.Game, v uuid.UUID) int {
				return effects.CountersOfKindAmongPermanents(g, v, effects.FloodCounter)
			},
		},
		{
			name: "FaceDownCreaturesOnBattlefield (Ixidron)",
			put: func(c *game.Card) {
				c.FaceDown = true
				c.FaceDownKind = game.FaceDownManifested
			},
			count: func(g *game.Game, v uuid.UUID) int {
				return effects.FaceDownCreaturesOnBattlefield(g, v)
			},
		},
		{
			name: "AttackingCreatureCount (Wingmate Roc, Veteran's Armaments)",
			put:  func(c *game.Card) { c.AttackingTarget = uuid.New() },
			count: func(g *game.Game, v uuid.UUID) int {
				return effects.AttackingCreatureCount(g, v)
			},
		},
		{
			name: "S82OldB365TappedLands (Ignition Team)",
			put: func(c *game.Card) {
				c.TypeLine = "Basic Land — Mountain"
				c.Tapped = true
			},
			count: func(g *game.Game, v uuid.UUID) int {
				return effects.S82OldB365TappedLands(g, v)
			},
		},
		{
			name: "PermanentsOnBattlefield, the cost path's CountBattlefield (Blasphemous Act)",
			put:  func(*game.Card) {},
			count: func(g *game.Game, v uuid.UUID) int {
				return effects.PermanentsOnBattlefield(effects.Creature())(game.CostQuery{
					Game: g, Controller: v, Card: game.Card{InstanceID: uuid.New(), Name: "Blasphemous Act"},
				})
			},
		},
	}
}

// pushCounted puts one permanent on each seat, dressed by put.
func pushCounted(g *game.Game, put func(c *game.Card)) {
	for _, p := range g.Seats {
		c := game.Card{
			InstanceID: uuid.New(), Name: "Counted", TypeLine: "Creature — Bear",
			Power: 1, Toughness: 1, Owner: p.ID, Controller: p.ID,
		}
		put(&c)
		g.Battlefield.PushTop(c)
	}
}

func readCount(g *game.Game, cc countCase, viewer uuid.UUID) (n int) {
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		n = cc.count(g, viewer)
	})
	return n
}

func TestEmperorSharedCountHelpersCountOnlyWithinRange(t *testing.T) {
	for _, cc := range countCases() {
		t.Run(cc.name, func(t *testing.T) {
			g := effectstest.NewEmperorCatalogGame(t)
			pushCounted(g, cc.put)
			if got := readCount(g, cc, g.Seats[0].ID); got != 3 {
				t.Errorf("a general on seat 0 counts %d, want 3 (its own and the seats on either side)", got)
			}

			ffa := effectstest.NewCatalogGame(t)
			pushCounted(ffa, cc.put)
			if got, want := readCount(ffa, cc, ffa.Seats[0].ID), len(ffa.Seats); got != want {
				t.Errorf("a free-for-all table counts %d, want %d", got, want)
			}
		})
	}
}
