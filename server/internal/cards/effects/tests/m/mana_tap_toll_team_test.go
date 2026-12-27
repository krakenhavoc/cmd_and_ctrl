package testsm

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// mana_tap_toll_team_test.go — tap73 (#8696). "Whenever an opponent taps
// …" reads CR 102.3's opponent: at a Two-Headed Giant table a teammate is
// not one. Vorinclex, Mana Web, War's Toll and Treasure Nabber compared
// the tapper with the row's controller ("another player"), so a
// teammate's copy fired on your tap, and the auto-tapper's toll (tap55,
// #8387) read it the same way and ranked your lands behind a Mind Stone.

const (
	tollManaWeb        = "82909ff4-f6f7-44f1-bbd0-6e54afa5ee6d"
	tollWarsToll       = "ba4e4afb-24bb-47de-aba8-89d21b11d45c"
	tollTreasureNabber = "20a6d576-a5b2-43b4-8be9-75be001e567d"
)

type teamTollRow struct{ name, typeLine, oracle string }

var teamTollRows = []teamTollRow{
	{"Vorinclex, Voice of Hunger", "Legendary Creature — Phyrexian Praetor", tollVorinclex},
	{"Mana Web", "Artifact", tollManaWeb},
	{"War's Toll", "Enchantment", tollWarsToll},
	{"Treasure Nabber", "Creature — Goblin Rogue", tollTreasureNabber},
}

// newTeamTollGame is a started Two-Headed Giant table in the first
// team's precombat main phase.
func newTeamTollGame(t *testing.T) *game.Game {
	t.Helper()
	g := game.NewGame()
	for i := 0; i < 4; i++ {
		deck := make([]game.Card, 20)
		for j := range deck {
			deck[j] = game.NewCard("basic-filler", uuid.Nil)
		}
		if _, err := g.AddPlayer(string(rune('A'+i)), deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	on := true
	if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{TwoHeadedGiant: &on}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	if err := g.Start(rand.New(rand.NewPCG(11, 22))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	effectstest.AdvanceToMain(t, g)
	return g
}

// teamTollSides is the active player, their teammate and an opponent.
func teamTollSides(t *testing.T, g *game.Game) (me, mate, opp *game.Player) {
	t.Helper()
	me = g.Seats[g.Turn.ActiveSeat]
	for _, p := range g.Seats {
		switch {
		case g.AreTeammates(me.ID, p.ID):
			mate = p
		case opp == nil && g.IsOpponent(me.ID, p.ID):
			opp = p
		}
	}
	if mate == nil || opp == nil {
		t.Fatal("no teammate or opponent at the table")
	}
	return me, mate, opp
}

// teamTollBoard is two Islands and a Mind Stone for the active player,
// with the row controlled by `who` ("" for none): mate or opp.
func teamTollBoard(t *testing.T, row teamTollRow, who string) (g *game.Game, me *game.Player, island, other, rock, src uuid.UUID) {
	t.Helper()
	g = newTeamTollGame(t)
	me, mate, opp := teamTollSides(t, g)
	switch who {
	case "mate":
		src = effectstest.PushCatalogPermanent(g, mate.ID, row.name, row.typeLine, row.oracle, false)
	case "opp":
		src = effectstest.PushCatalogPermanent(g, opp.ID, row.name, row.typeLine, row.oracle, false)
	}
	island = effectstest.PushLandFor(g, me.ID, "Island", "Basic Land — Island")
	other = effectstest.PushLandFor(g, me.ID, "Island", "Basic Land — Island")
	rock = effectstest.PushCatalogPermanent(g, me.ID, "Mind Stone", "Artifact", tollMindStone, false)
	return g, me, island, other, rock, src
}

// A teammate's row is no toll: the {1} is planned as on a board without
// it. An opponent's still is (the guard that the board can tell).
func TestAutoTapIgnoresATeammatesTapToll(t *testing.T) {
	for _, row := range teamTollRows {
		plan := func(who string) []bool {
			g, me, island, other, rock, _ := teamTollBoard(t, row, who)
			p, ok := g.AutoTapForCost(me.ID, tollCost(t, "{1}"), 0)
			if !ok {
				t.Fatalf("%s (%s): {1} unpayable", row.name, who)
			}
			return []bool{slices.Contains(p, island) || slices.Contains(p, other), slices.Contains(p, rock)}
		}
		bare, mate, opp := plan(""), plan("mate"), plan("opp")
		if !slices.Equal(mate, bare) {
			t.Errorf("%s: a teammate's copy planned {1} as [land rock] %v, want %v as with none", row.name, mate, bare)
		}
		// Treasure Nabber watches artifacts, and a {1} takes a land first
		// with or without it: the guard has nothing to tell there.
		if row.oracle != tollTreasureNabber && slices.Equal(opp, bare) {
			t.Errorf("%s: an opponent's copy planned {1} as %v, the same as with none: the guard can't tell", row.name, opp)
		}
	}
}

// A teammate's tap for mana fires none of the rows; an opponent's does.
func TestTapTollRowsIgnoreATeammatesTap(t *testing.T) {
	for _, row := range teamTollRows {
		for _, who := range []string{"mate", "opp"} {
			g, me, island, _, rock, src := teamTollBoard(t, row, who)
			tapped := island
			if row.oracle == tollTreasureNabber {
				tapped = rock
			}
			if err := g.ActivateManaAbility(me.ID, tapped, 0, game.ManaAbilityParams{}); err != nil {
				t.Fatalf("%s (%s): tap: %v", row.name, who, err)
			}
			got := effectstest.TriggersOnStackFrom(g, src)
			if want := map[string]int{"mate": 0, "opp": 1}[who]; got != want {
				t.Errorf("%s controlled by the %s: %d triggers on the active player's tap, want %d", row.name, who, got, want)
			}
		}
	}
}
