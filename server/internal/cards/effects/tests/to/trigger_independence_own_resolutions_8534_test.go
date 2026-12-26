package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_own_resolutions_8534_test.go — #8534: Tannuk,
// Memorial Ensign's landfall ("1 damage to each opponent; if this is the
// second time this ability has resolved this turn, draw a card") was a
// closure, so every batch it sat in asked "The game can't yet compare
// Tannuk, Memorial Ensign's trigger with the others" (trig80's audit, 29
// prompts in 8 games, beside Courser of Kruphix's gain and Rampaging
// Baloths' Beast). Its count is its own row's, which no other row moves.

const (
	t83TannukOracle    = "76cb1912-3791-44b8-b594-b92dab21bafc"
	t83CourserOracle   = "46779609-4fa7-4fd2-b5b4-7d4d749339e6"
	t83BalothsOracle   = "2d3e6549-6cc6-434f-a189-ba3b55e64c34"
	t83NivMizzetOracle = "33666a98-812f-4892-9f8d-33e0cbecc340"
)

var (
	t83Tannuk  = [3]string{"Tannuk, Memorial Ensign", "Legendary Creature — Kavu Pilot", t83TannukOracle}
	t83Courser = [3]string{"Courser of Kruphix", "Enchantment Creature — Centaur", t83CourserOracle}
	t83Baloths = [3]string{"Rampaging Baloths", "Creature — Beast", t83BalothsOracle}
)

// t83Landfall puts the named permanents under the active player, then
// lands enter one at a time, each settled: it returns the first
// trigger-order prompt seen, if any, and the life and hand changes.
func t83Landfall(t *testing.T, lands int, mine [][3]string, theirs [][3]string) (first *game.PendingChoice, drew, oppLost int) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	for _, p := range mine {
		effectstest.PushCatalogPermanent(g, me.ID, p[0], p[1], p[2], false)
	}
	for _, p := range theirs {
		effectstest.PushCatalogPermanent(g, opp.ID, p[0], p[1], p[2], false)
	}
	effectstest.ToMain(t, g)
	hand, oppLife := me.Hand.Size(), opp.Life
	for i := 0; i < lands; i++ {
		effectstest.B34LandEntersByEffect(t, g, me, "Forest", "Basic Land — Forest")
		if ch := t61Settle(t, g); ch != nil && first == nil {
			first = ch
		}
	}
	return first, me.Hand.Size() - hand, oppLife - opp.Life
}

// Tannuk beside Courser's gain, or beside a Beast: the ping, the draw and
// the gain or the token touch nothing of each other's, so no order shows.
// The second land draws.
func TestTannukBesideAGainOrATokenDoesNotAsk(t *testing.T) {
	for name, other := range map[string][3]string{
		"Courser of Kruphix": t83Courser,
		"Rampaging Baloths":  t83Baloths,
	} {
		t.Run(name, func(t *testing.T) {
			first, drew, lost := t83Landfall(t, 2, [][3]string{t83Tannuk, other}, nil)
			if first != nil {
				t.Fatalf("Tannuk beside %s asked: %q", name, first.TriggerOrderWhy)
			}
			if drew != 1 {
				t.Errorf("drew %d over two lands, want 1 (the second resolution)", drew)
			}
			if lost != 2 {
				t.Errorf("the opponent lost %d, want 2", lost)
			}
		})
	}
}

// Tannuk's draw is declared as if it runs, so a board that reacts to it
// still asks, whichever resolution it is: Niv-Mizzet, Parun's "whenever
// you draw a card, deal 1 damage to any target". Fate Unraveler's ping
// of the drawer, by contrast, commutes with the ping and the gain (#8152).
func TestTannukBesideAGainStillAsksWhenTheBoardWatchesTheDraw(t *testing.T) {
	first, _, _ := t83Landfall(t, 1, [][3]string{t83Tannuk, t83Courser, {"Niv-Mizzet, Parun", "Legendary Creature — Dragon Wizard", t83NivMizzetOracle}}, nil)
	if first == nil {
		t.Fatal("Tannuk beside Courser with Niv-Mizzet watching draws did not ask")
	}
}

// Tannuk alone: the first land doesn't draw, the second does, the third
// doesn't (the count is the row's own, this resolution counted).
func TestTannukDrawsOnlyOnTheSecondResolution(t *testing.T) {
	_, drew, lost := t83Landfall(t, 3, [][3]string{t83Tannuk}, nil)
	if drew != 1 || lost != 3 {
		t.Fatalf("three lands: drew %d and the opponent lost %d, want 1 and 3", drew, lost)
	}
}

const (
	t83RoseRoomOracle = "d73f02e0-53fa-4437-ab3a-89a9a1db27c5"
	t83RoseRoomLabel  = "Rose Room Treasurer — create a Treasure token, or you may pay {X} to deal X damage to any target"
)

// t83RoseRoomBeside puts Rose Room Treasurer and Soul Warden under the
// active player, notes Rose Room's row as resolved `before` times this
// turn, and casts a vanilla creature: Rose Room's item beside Soul
// Warden's gain.
func t83RoseRoomBeside(t *testing.T, before int) (*game.Game, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	rose := effectstest.PushCatalogPermanent(g, me.ID, "Rose Room Treasurer", "Creature — Ogre Warrior", t83RoseRoomOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Soul Warden", "Creature — Human Cleric", effectstest.B04SoulWardenOracle, false)
	effectstest.ToMain(t, g)
	g.WithWriteLock(func() {
		for i := 0; i < before; i++ {
			g.NoteDoneThisTurn(rose, t83RoseRoomLabel)
		}
	})
	t61CastCreature(t, g, "Grizzly Bears", "Creature — Bear", "")
	return g, rose
}

// The first and second resolutions make a Treasure, which no other item
// and nothing on the board sees: every order is the same game.
func TestRoseRoomTreasurersTreasureBesideAGainDoesNotAsk(t *testing.T) {
	for _, before := range []int{0, 1} {
		g, _ := t83RoseRoomBeside(t, before)
		me := g.Seats[0]
		life := me.Life
		if ch := t61Settle(t, g); ch != nil {
			t.Fatalf("resolution %d: Rose Room Treasurer's Treasure beside Soul Warden's gain asked: %q", before+1, ch.TriggerOrderWhy)
		}
		if got := t832Count(g, me.ID, "Treasure"); got != 1 {
			t.Errorf("resolution %d: %d Treasures, want 1", before+1, got)
		}
		if me.Life != life+1 {
			t.Errorf("resolution %d: life %d → %d, want +1", before+1, life, me.Life)
		}
	}
}

// The third resolution offers the {X} payment and its damage to any
// target, which the step leaves undescribed: the batch still asks.
func TestRoseRoomTreasurersThirdResolutionStillAsks(t *testing.T) {
	g, _ := t83RoseRoomBeside(t, 2)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Fatal("Rose Room Treasurer's third resolution beside Soul Warden's gain did not ask")
	}
}

func t832Count(g *game.Game, p uuid.UUID, name string) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == p && c.Name == name {
			n++
		}
	}
	return n
}
