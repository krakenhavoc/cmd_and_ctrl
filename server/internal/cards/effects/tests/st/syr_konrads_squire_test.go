package testsst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// syr_konrads_squire_test.go — S9-14: one trigger over the Squire's own
// moves, once per move, driven through the engine's zone doors.

const syrKonradsSquireOracle = "700ebb6e-3b8e-458d-9051-636c4cf651dc"

func squireCard(owner uuid.UUID) game.Card {
	c := game.NewCard("Syr Konrad's Squire", owner)
	c.TypeLine = "Creature — Human Knight"
	c.ManaCost = "{1}{B}"
	c.OracleID = syrKonradsSquireOracle
	c.Power, c.Toughness = 2, 2
	return c
}

// squireTriggers counts the Squire's triggered items, waiting or on the
// stack.
func squireTriggers(g *game.Game, src uuid.UUID) int {
	n := 0
	for _, item := range g.StackMeta {
		if item != nil && item.Kind == game.StackItemTriggered && item.SourceCardID == src {
			n++
		}
	}
	for _, item := range g.PendingTriggers {
		if item != nil && item.SourceCardID == src {
			n++
		}
	}
	return n
}

func squireTable(t *testing.T) (*game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMainOf(t, g, 0)
	return g, g.Seats[0]
}

func TestSyrKonradsSquireEachMoveTriggersOnce(t *testing.T) {
	cases := []struct {
		name string
		move func(t *testing.T, g *game.Game, me *game.Player) uuid.UUID
		want int
	}{
		{"dies", func(t *testing.T, g *game.Game, me *game.Player) uuid.UUID {
			id := effectstest.PushBattlefieldCardWithTimestamp(g, squireCard(me.ID))
			g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(id) })
			return id
		}, 1},
		{"discarded", func(t *testing.T, g *game.Game, me *game.Player) uuid.UUID {
			c := squireCard(me.ID)
			me.Hand.PushTop(c)
			g.WithWriteLock(func() { _ = g.DiscardCardsKeyedForEffect(me.ID, []uuid.UUID{c.InstanceID}, uuid.Nil, game.KeyedTail{}) })
			return c.InstanceID
		}, 1},
		{"milled", func(t *testing.T, g *game.Game, me *game.Player) uuid.UUID {
			c := squireCard(me.ID)
			me.Library.PushTop(c)
			g.WithWriteLock(func() { _ = g.MillNForEffect(me.ID, 1) })
			return c.InstanceID
		}, 1},
		{"exiled from your graveyard (two clauses, one event)", func(t *testing.T, g *game.Game, me *game.Player) uuid.UUID {
			c := squireCard(me.ID)
			me.Graveyard.PushTop(c)
			g.WithWriteLock(func() { _ = g.ExileCardForEffect(c.InstanceID) })
			return c.InstanceID
		}, 1},
		{"exiled from the battlefield", func(t *testing.T, g *game.Game, me *game.Player) uuid.UUID {
			id := effectstest.PushBattlefieldCardWithTimestamp(g, squireCard(me.ID))
			g.WithWriteLock(func() { _ = g.ExileCardForEffect(id) })
			return id
		}, 1},
		{"returned to hand from the graveyard", func(t *testing.T, g *game.Game, me *game.Player) uuid.UUID {
			c := squireCard(me.ID)
			me.Graveyard.PushTop(c)
			g.WithWriteLock(func() { _ = g.ReturnFromGraveyardForEffect(c.InstanceID, game.ZoneHand) })
			return c.InstanceID
		}, 1},
		{"returned to the battlefield from the graveyard", func(t *testing.T, g *game.Game, me *game.Player) uuid.UUID {
			c := squireCard(me.ID)
			me.Graveyard.PushTop(c)
			g.WithWriteLock(func() { _ = g.ReturnFromGraveyardForEffect(c.InstanceID, game.ZoneBattlefield) })
			return c.InstanceID
		}, 1},
		{"bounced from the battlefield", func(t *testing.T, g *game.Game, me *game.Player) uuid.UUID {
			id := effectstest.PushBattlefieldCardWithTimestamp(g, squireCard(me.ID))
			g.WithWriteLock(func() { _ = g.BounceToHandForEffect(id) })
			return id
		}, 1},
		{"put into your library from the hand", func(t *testing.T, g *game.Game, me *game.Player) uuid.UUID {
			c := squireCard(me.ID)
			me.Hand.PushTop(c)
			if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneLibrary, Owner: me.ID}, c.InstanceID); err != nil {
				t.Fatalf("move: %v", err)
			}
			return c.InstanceID
		}, 1},
		{"phased out", func(t *testing.T, g *game.Game, me *game.Player) uuid.UUID {
			id := effectstest.PushBattlefieldCardWithTimestamp(g, squireCard(me.ID))
			g.WithWriteLock(func() { _ = g.PhaseOutForEffect(uuid.Nil, id) })
			return id
		}, 1},
		{"cast from your graveyard", func(t *testing.T, g *game.Game, me *game.Player) uuid.UUID {
			c := squireCard(me.ID)
			me.Graveyard.PushTop(c)
			g.GrantCastPermissionOverCardForEffect(c.InstanceID, game.CastPermission{Player: me.ID, Zone: game.ZoneGraveyard,
				Duration: game.WhileInZoneDuration(), Source: uuid.New()})
			effectstest.FloatForTest(g, me, "BB")
			if err := g.CastSpell(me.ID, c.InstanceID, game.CastSpellParams{FromZone: string(game.ZoneGraveyard), Strict: true}); err != nil {
				t.Fatalf("cast from the graveyard: %v", err)
			}
			return c.InstanceID
		}, 1},
		{"cast from the hand: not a listed move", func(t *testing.T, g *game.Game, me *game.Player) uuid.UUID {
			c := squireCard(me.ID)
			me.Hand.PushTop(c)
			me.ManaPool.AddMana(game.ManaToken{Color: "B"}, game.ManaToken{Color: "B"})
			if err := g.CastSpell(me.ID, c.InstanceID, game.CastSpellParams{}); err != nil {
				t.Fatalf("cast: %v", err)
			}
			return c.InstanceID
		}, 0},
		{"drawn: not a listed move", func(t *testing.T, g *game.Game, me *game.Player) uuid.UUID {
			c := squireCard(me.ID)
			me.Library.PushTop(c)
			if err := g.DrawCard(me.ID); err != nil {
				t.Fatalf("draw: %v", err)
			}
			return c.InstanceID
		}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g, me := squireTable(t)
			id := tc.move(t, g, me)
			if got := squireTriggers(g, id); got != tc.want {
				t.Fatalf("%d triggers, want %d", got, tc.want)
			}
		})
	}
}

func TestSyrKonradsSquireDealsOneToEachOpponent(t *testing.T) {
	g, me := squireTable(t)
	before := make([]int, len(g.Seats))
	for i, p := range g.Seats {
		before[i] = p.Life
	}
	id := effectstest.PushBattlefieldCardWithTimestamp(g, squireCard(me.ID))
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(id) })
	effectstest.PassPriorityAroundTable(t, g)
	for i, p := range g.Seats {
		want := before[i] - 1
		if p.ID == me.ID {
			want = before[i]
		}
		if p.Life != want {
			t.Errorf("seat %d life %d, want %d", i, p.Life, want)
		}
	}
}
