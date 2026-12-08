package testst

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// the_good_gamers_test.go — S82 seam S10-20 (#6479), owner answer Q28 (b).

const goodGamersOracle = "52072751-bceb-40a4-ae37-29ec89faca36"

// goodGamersNamesOf is the effective names of the permanents seat p controls
// whose name begins with "The Good Gamers", sorted.
func goodGamersNamesOf(g *game.Game, p uuid.UUID) []string {
	var out []string
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		for _, c := range g.Battlefield.Cards {
			n := c.Effective().Name
			if n == "" {
				n = c.Name
			}
			if c.Controller == p && strings.HasPrefix(n, "The Good Gamers") {
				out = append(out, n)
			}
		}
	})
	slices.Sort(out)
	return out
}

func TestTheGoodGamersMakesXCopiesWithUniqueNames(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PaCast(t, g, "The Good Gamers", "Legendary Creature — Human Gamer", "{X}{U}{R}{W}", goodGamersOracle,
		game.CastSpellParams{XValue: 2})
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	got := goodGamersNamesOf(g, me.ID)
	want := []string{"The Good Gamers", "The Good Gamers 2", "The Good Gamers 3"}
	if !slices.Equal(got, want) {
		t.Fatalf("names %v, want %v (the legend rule must see three different names)", got, want)
	}
}

// The names skip one another permanent already has.
func TestTheGoodGamersNamesAreUniqueAcrossTheBattlefield(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "The Good Gamers 2", TypeLine: "Creature — Test", Power: 1, Toughness: 1})
	effectstest.PaCast(t, g, "The Good Gamers", "Legendary Creature — Human Gamer", "{X}{U}{R}{W}", goodGamersOracle,
		game.CastSpellParams{XValue: 1})
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	got := goodGamersNamesOf(g, me.ID)
	want := []string{"The Good Gamers", "The Good Gamers 3"}
	if !slices.Equal(got, want) {
		t.Fatalf("names %v, want %v", got, want)
	}
}

// goodGamersCommander puts a commander card of p's in p's command zone.
func goodGamersCommander(g *game.Game, p *game.Player, name string) uuid.UUID {
	c := game.NewCommander(name, p.ID)
	c.Owner, c.Controller, c.IsCommander = p.ID, p.ID, true
	g.WithWriteLock(func() { p.Command.PushTop(c) })
	return c.InstanceID
}

func TestTheGoodGamersDamageToAnOpponentCountsForYourCommander(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	cmd := goodGamersCommander(g, me, "My Commander")
	gamers := effectstest.PushCatalogPermanent(g, me.ID, "The Good Gamers", "Legendary Creature — Human Gamer", goodGamersOracle, false)
	g.WithWriteLock(func() {
		_ = g.DealDamageToPlayerForEffect(gamers, opp.ID, 3)
		_ = g.DealDamageToPlayerForEffect(gamers, me.ID, 2) // not an opponent
	})
	if n := opp.CommanderDamage[cmd]; n != 3 {
		t.Errorf("opponent's commander damage from my commander = %d, want 3", n)
	}
	if n := me.CommanderDamage[cmd]; n != 0 {
		t.Errorf("damage to me counted %d commander damage", n)
	}
	// Any other creature's noncombat damage is not commander damage.
	other := effectstest.Pr7Creature(g, me.ID, "Other", 2)
	g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(other, opp.ID, 2) })
	if n := opp.CommanderDamage[cmd]; n != 3 {
		t.Errorf("another creature's damage counted: %d", n)
	}
}

// CR 702.124e: with two commanders, its controller chooses which one.
func TestTheGoodGamersAsksWhichOfTwoCommanders(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	first := goodGamersCommander(g, me, "First Partner")
	second := goodGamersCommander(g, me, "Second Partner")
	gamers := effectstest.PushCatalogPermanent(g, me.ID, "The Good Gamers", "Legendary Creature — Human Gamer", goodGamersOracle, false)
	g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(gamers, opp.ID, 4) })
	if opp.CommanderDamage[first]+opp.CommanderDamage[second] != 0 {
		t.Fatal("the damage counted before the choice")
	}
	effectstest.SlChoose(t, g, me.ID, second)
	if opp.CommanderDamage[second] != 4 || opp.CommanderDamage[first] != 0 {
		t.Fatalf("tallies %d / %d, want 0 / 4", opp.CommanderDamage[first], opp.CommanderDamage[second])
	}
}

// goodGamersCommanderTable starts a two-seat Commander game whose seat 0 has
// The Good Gamers as its commander, with seat 0 taking the first turn.
func goodGamersCommanderTable(t *testing.T) *game.Game {
	t.Helper()
	g := game.NewGame()
	for i := range 2 {
		c := game.NewCommander(fmt.Sprintf("Commander %d", i+1), uuid.Nil)
		if i == 0 {
			c = game.Card{InstanceID: uuid.New(), IsCommander: true, Name: "The Good Gamers", OracleID: goodGamersOracle,
				TypeLine: "Legendary Creature — Human Gamer", ManaCost: "{X}{U}{R}{W}", Colors: []string{"U", "R", "W"},
				ColorIdentity: []string{"U", "R", "W"}, Power: 2, Toughness: 2}
		}
		deck := []game.Card{c}
		for range 99 {
			deck = append(deck, game.NewCard("basic-filler", uuid.Nil))
		}
		if _, err := g.AddPlayer(fmt.Sprintf("P%d", i+1), deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(5, 8))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	return g
}

// Establishing Shot: from the command zone, at the first upkeep only.
func TestTheGoodGamersEstablishingShotFromTheCommandZone(t *testing.T) {
	g := goodGamersCommanderTable(t)
	var owner, opp *game.Player
	for _, p := range g.Seats {
		if p.Command != nil && len(p.Command.Cards) > 0 && p.Command.Cards[0].Name == "The Good Gamers" {
			owner = p
		} else {
			opp = p
		}
	}
	if owner == nil || opp == nil {
		t.Fatal("no Good Gamers commander")
	}
	// Walk to the owner's first upkeep and let the trigger resolve.
	for i := 0; i < 40 && g.TurnsBegunFor(owner.ID) < 1; i++ {
		effectstest.PassPriorityAroundTable(t, g)
		if g.TurnsBegunFor(owner.ID) < 1 {
			if err := g.PassPriority(); err != nil {
				t.Fatalf("pass: %v", err)
			}
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != 38 {
		t.Fatalf("opponent life %d after Establishing Shot, want 38", opp.Life)
	}
	if owner.Life != 40 {
		t.Fatalf("owner life %d, want 40", owner.Life)
	}
}
