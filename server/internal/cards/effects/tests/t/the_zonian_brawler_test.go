package testst

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// the_zonian_brawler_test.go — S82 seam S10-20 (#6479), owner reading Q27:
// a fighting or biting creature you control that deals lethal damage to a
// creature makes a Food and draws a card; combat damage and damage that is
// not a fight or bite do not count.

const (
	zonianBrawlerOracle = "6312866b-df78-4a07-8279-0b9a24c051b3"
	zonianPreyUpon      = "b3c12848-528d-4005-878f-4f950a07240a"
)

// zonianFacts installs the oracle texts of the spells the tests cast, so the
// engine can tell a fight and a bite from other damage.
func zonianFacts(t *testing.T) {
	effectstest.InstallOracleFacts(t, effectstest.FakeOracleFacts{
		effectstest.B26BiteDownOracle:         {Name: "Bite Down", Text: "Target creature you control deals damage equal to its power to target creature or planeswalker you don't control."},
		zonianPreyUpon:                        {Name: "Prey Upon", Text: "Target creature you control fights target creature you don't control.", Keywords: []string{"Fight"}},
		effectstest.IncubBLightningBoltOracle: {Name: "Lightning Bolt", Text: "Lightning Bolt deals 3 damage to any target."},
	})
}

// zonianTable is a table with The Zonian Brawler under seat 0's control.
func zonianTable(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	zonianFacts(t)
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "The Zonian Brawler", "Legendary Creature — Zonian Gamer", zonianBrawlerOracle, false)
	return g, me, opp
}

func zonianHand(g *game.Game, p *game.Player) int {
	var n int
	g.ReadSnapshot(func() { n = len(p.Hand.Cards) })
	return n
}

func zonianCast(t *testing.T, g *game.Game, p *game.Player, name, oracle string, targets ...uuid.UUID) {
	t.Helper()
	effectstest.CastCopyTarget(t, g, p, name, "Instant", oracle, game.CastSpellParams{Targets: effectstest.CardTargets(targets...)})
	effectstest.PassPriorityAroundTable(t, g)
}

func TestZonianBrawlerBiteForLethalMakesFoodAndDraws(t *testing.T) {
	g, me, opp := zonianTable(t)
	biter := effectstest.Pr7Creature(g, me.ID, "Biter", 4)
	victim := effectstest.Pr7Creature(g, opp.ID, "Victim", 1) // toughness 4
	hand := zonianHand(g, me)
	zonianCast(t, g, me, "Bite Down", effectstest.B26BiteDownOracle, biter, victim)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.BattlefieldNamed(g, me.ID, "Food"); n != 1 {
		t.Fatalf("Food tokens = %d, want 1", n)
	}
	if got := zonianHand(g, me); got != hand+1 {
		t.Fatalf("hand = %d, want %d (a card drawn)", got, hand+1)
	}
}

func TestZonianBrawlerBiteThatIsNotLethalDoesNothing(t *testing.T) {
	g, me, opp := zonianTable(t)
	biter := effectstest.Pr7Creature(g, me.ID, "Biter", 3)
	victim := effectstest.Pr7Creature(g, opp.ID, "Victim", 1) // toughness 4
	zonianCast(t, g, me, "Bite Down", effectstest.B26BiteDownOracle, biter, victim)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.BattlefieldNamed(g, me.ID, "Food"); n != 0 {
		t.Fatalf("3 damage to a 4-toughness creature made %d Food", n)
	}
}

// Damage already marked counts toward lethal (CR 120.6).
func TestZonianBrawlerMarkedDamageMakesABiteLethal(t *testing.T) {
	g, me, opp := zonianTable(t)
	biter := effectstest.Pr7Creature(g, me.ID, "Biter", 3)
	victim := effectstest.Pr7Creature(g, opp.ID, "Victim", 1) // toughness 4
	g.WithWriteLock(func() { effectstest.BattlefieldCardFor(g, victim).DamageMarked = 1 })
	zonianCast(t, g, me, "Bite Down", effectstest.B26BiteDownOracle, biter, victim)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.BattlefieldNamed(g, me.ID, "Food"); n != 1 {
		t.Fatalf("Food tokens = %d, want 1", n)
	}
}

func TestZonianBrawlerFightForLethalTriggersOnlyForYourCreature(t *testing.T) {
	g, me, opp := zonianTable(t)
	mine := effectstest.Pr7Creature(g, me.ID, "Mine", 4)
	theirs := effectstest.Pr7Creature(g, opp.ID, "Theirs", 4)
	zonianCast(t, g, me, "Prey Upon", zonianPreyUpon, mine, theirs)
	effectstest.PassPriorityAroundTable(t, g)
	// Both dealt lethal damage; only the one I control is mine.
	if n := effectstest.BattlefieldNamed(g, me.ID, "Food"); n != 1 {
		t.Fatalf("Food tokens = %d, want 1", n)
	}
}

func TestZonianBrawlerLethalDamageThatIsNoBiteDoesNothing(t *testing.T) {
	g, me, opp := zonianTable(t)
	effectstest.Pr7Creature(g, me.ID, "Mine", 3)
	victim := effectstest.Pr7Creature(g, opp.ID, "Victim", 1)
	g.WithWriteLock(func() { effectstest.BattlefieldCardFor(g, victim).DamageMarked = 1 })
	zonianCast(t, g, me, "Lightning Bolt", effectstest.IncubBLightningBoltOracle, victim)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.BattlefieldNamed(g, me.ID, "Food"); n != 0 {
		t.Fatalf("Lightning Bolt made %d Food", n)
	}
}

// zonianCommanderTable starts a two-seat Commander game whose seat 0 has The
// Zonian Brawler as its commander and a 60-card deck; seat 1 has a 100-card
// deck with an ordinary commander. Every hand is kept.
func zonianCommanderTable(t *testing.T) *game.Game {
	t.Helper()
	g := game.NewGame()
	for i := range 2 {
		c := game.NewCommander(fmt.Sprintf("Commander %d", i+1), uuid.Nil)
		n := 99
		if i == 0 {
			n = 59
			c = game.Card{InstanceID: uuid.New(), IsCommander: true, Name: "The Zonian Brawler", OracleID: zonianBrawlerOracle,
				TypeLine: "Legendary Creature — Zonian Gamer", ManaCost: "{2}{R}{G}", Colors: []string{"R", "G"},
				ColorIdentity: []string{"R", "G"}, Power: 4, Toughness: 4}
		}
		deck := []game.Card{c}
		for range n {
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

// "If The Zonian Brawler is your commander, your minimum deck size is 60 and
// your starting life total is 30": in place of Commander's 40 and 100, for its
// owner only.
func TestZonianBrawlerAsCommanderSetsStartingLifeAndMinimumDeck(t *testing.T) {
	g := zonianCommanderTable(t)
	me, opp := g.Seats[0], g.Seats[1]
	var myMin, oppMin, myOver int
	g.ReadSnapshot(func() {
		myMin, oppMin = g.MinimumDeckSizeOf(me.ID), g.MinimumDeckSizeOf(opp.ID)
		myOver = g.StartingLibraryOverMinimumOf(me.ID)
	})
	if me.Life != 30 || me.StartingLife != 30 {
		t.Errorf("the Brawler's owner: life %d, starting %d; want 30", me.Life, me.StartingLife)
	}
	if opp.Life != 40 {
		t.Errorf("the opponent: life %d; want 40", opp.Life)
	}
	if myMin != 60 || oppMin != 100 || myOver != 0 {
		t.Errorf("minimum deck sizes %d and %d (over by %d); want 60 and 100 (0)", myMin, oppMin, myOver)
	}
}
