package testsa

import (
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap69_team_pump_test.go — tap69 (#8608). Castle Embereth's
// "{1}{R}{R}, {T}: Creatures you control get +1/+0" is a held ability
// (tap24) and a Keep source (#6690), so the auto-tapper kept it payable
// over a second held {U}{W}. With no creature to pump it does nothing
// (CR 611.2c), so the Castle's {R} pays the generic and both held cards
// stay payable. Ordering only (#1212).

const (
	tap69MysticGateOracle     = "e9f5feb2-2c1a-46ce-885a-4f378d7d10af"
	tap69ArcaneSignetOracle   = "0bc7f093-bef0-4f1a-852c-4b75ebf54838"
	tap69AdarkarWastesOracle  = "d5ad26cc-2bdb-46b7-b8bf-dd099d5fa09b"
	tap69CastleEmberethOracle = "91fbb25b-8521-483f-88b0-77778d25f7fd"
	tap69CityOfBrassOracle    = "f25351e3-539b-4bbc-b92d-6480acf4d722"
)

// tap69Table is a started four-seat catalog game, Two-Headed Giant when
// asked, with the turn cursor on `step` of seat `active`.
func tap69Table(t *testing.T, twoHG bool, active int, step game.Step) *game.Game {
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
	if twoHG {
		on := true
		if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{TwoHeadedGiant: &on}); err != nil {
			t.Fatalf("Two-Headed Giant: %v", err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(11, 22))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	for i := 0; i < 200 && !(g.Turn.ActiveSeat == active && g.Turn.Step == step); i++ {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
	if g.Turn.ActiveSeat != active || g.Turn.Step != step {
		t.Fatalf("never reached seat %d's %s", active, step)
	}
	return g
}

// tap69Cast deals seat `seat` the issue's Jeskai board and two held
// {U}{W} instants, casts {1}{U} with auto-tap and returns the Castle's
// and the Adarkar Wastes' ids.
func tap69Cast(t *testing.T, g *game.Game, seat int, creature bool) (castle, wastes uuid.UUID) {
	t.Helper()
	me := g.Seats[seat]
	effectstest.RiderGiveImportedCommander(g, me, "Probe Commander", "", []string{"W", "U", "R"})
	effectstest.PushCatalogPermanent(g, me.ID, "Mystic Gate", "Land", tap69MysticGateOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Arcane Signet", "Artifact", tap69ArcaneSignetOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Arcane Signet", "Artifact", tap69ArcaneSignetOracle, false)
	wastes = effectstest.PushCatalogPermanent(g, me.ID, "Adarkar Wastes", "Land", tap69AdarkarWastesOracle, false)
	castle = effectstest.PushCatalogPermanent(g, me.ID, "Castle Embereth", "Land", tap69CastleEmberethOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "City of Brass", "Land", tap69CityOfBrassOracle, false)
	if creature {
		effectstest.PushVanillaCreature(g, me.ID, "Grizzly Bears", 2, 2)
	}
	effectstest.HandSpell(me, "Held Instant", "Instant", "{U}{W}")
	effectstest.HandSpell(me, "Held Instant", "Instant", "{U}{W}")
	g.BumpLayerVersionForTest()
	g.WithWriteLock(func() { g.Turn.PriorityHolder = seat })
	spell := effectstest.HandSpell(me, "Probe Instant", "Instant", "{1}{U}")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("auto-tapped cast of {1}{U}: %v", err)
	}
	return castle, wastes
}

func tap69Teammate(g *game.Game, seat int) int {
	for i, p := range g.Seats {
		if i != seat && p.Team == g.Seats[seat].Team {
			return i
		}
	}
	return -1
}

func TestTap69TeamPumpWithNoCreatureIsNotKeptOverAHeldCard(t *testing.T) {
	cases := []struct {
		name   string
		twoHG  bool
		active int
		step   game.Step
		caster func(g *game.Game) int
	}{
		{"four-seat, own main phase", false, 0, game.StepPrecombatMain, func(*game.Game) int { return 0 }},
		{"four-seat, an opponent's end step", false, 1, game.StepEnd, func(*game.Game) int { return 0 }},
		{"Two-Headed Giant, primary player", true, 0, game.StepPrecombatMain, func(*game.Game) int { return 0 }},
		{"Two-Headed Giant, teammate", true, 0, game.StepPrecombatMain, func(g *game.Game) int { return tap69Teammate(g, 0) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := tap69Table(t, tc.twoHG, tc.active, tc.step)
			castle, wastes := tap69Cast(t, g, tc.caster(g), false)
			assertTapped(t, g, castle, true, "Castle Embereth (no creature to pump)")
			assertTapped(t, g, wastes, false, "Adarkar Wastes (funds Mystic Gate for the second held {U}{W})")
		})
	}
}

// Guard: with a creature to pump, the Castle's ability is a held ability
// again, and the payment keeps it payable as before.
func TestTap69TeamPumpWithACreatureStaysHeld(t *testing.T) {
	g := tap69Table(t, false, 0, game.StepPrecombatMain)
	castle, _ := tap69Cast(t, g, 0, true)
	assertTapped(t, g, castle, false, "Castle Embereth (a creature to pump)")
}
