package testsu

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// wildgrowth_archaic_autotap_test.go — #7703: auto-pay for Wildgrowth
// Archaic's {2/G}{2/G} beside a Sol Ring taps no land that adds no colour.
// A second Mountain spends no new colour, so it buys no counter: the
// payment that leaves it untapped spends the same colours.

// archaicAutoBoard seats the active player at main with a Sol Ring and
// the named basics, and Wildgrowth Archaic in hand.
func archaicAutoBoard(t *testing.T, lands ...string) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Sol Ring", "Artifact", effectstest.WishSolRingOracle, false)
	basics := map[string]string{
		"Island": "Basic Land — Island", "Mountain": "Basic Land — Mountain", "Forest": "Basic Land — Forest",
	}
	for _, name := range lands {
		if _, err := g.SpawnCards(me.ID, me.ID, game.ZoneBattlefield, game.Card{Name: name, TypeLine: basics[name]}, 1); err != nil {
			t.Fatalf("spawn %s: %v", name, err)
		}
	}
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Wildgrowth Archaic", TypeLine: "Creature — Avatar",
			ManaCost: "{2/G}{2/G}", OracleID: wildgrowthArchaicOracle, Owner: me.ID, Controller: me.ID,
			PrintedPTKnown: true})
	})
	return g, me, id
}

// archaicUntapped is the names of the untapped permanents `p` controls,
// and the mana left floating.
func archaicUntapped(g *game.Game, p *game.Player) (untapped []string, floating int) {
	g.WithWriteLock(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Controller == p.ID && !c.Tapped && c.Name != "Wildgrowth Archaic" {
				untapped = append(untapped, c.Name)
			}
		}
		floating = p.ManaPool.Total()
	})
	return untapped, floating
}

func TestWildgrowthArchaicAutoPayTapsNoLandThatAddsNoColour(t *testing.T) {
	for _, tc := range []struct {
		name         string
		lands        []string
		wantUntapped []string // nil: everything taps
		wantColours  int
	}{
		{"Sol Ring and three Mountains", []string{"Mountain", "Mountain", "Mountain"}, []string{"Mountain"}, 1},
		{"Sol Ring, two Mountains and an Island", []string{"Mountain", "Mountain", "Island"}, []string{"Mountain"}, 2},
		{"Sol Ring, a Forest and a Mountain", []string{"Forest", "Mountain"}, nil, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, me, id := archaicAutoBoard(t, tc.lands...)
			if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, AutoTap: true, FromZone: "hand"}); err != nil {
				t.Fatalf("cast: %v", err)
			}
			item := g.StackMeta[id]
			if item == nil {
				t.Fatal("Wildgrowth Archaic is not on the stack")
			}
			if got := item.Paid.ColorsSpentCount(); got != tc.wantColours {
				t.Errorf("%d colours spent, want %d (%+v)", got, tc.wantColours, item.Paid.Mana)
			}
			untapped, floating := archaicUntapped(g, me)
			if len(untapped) != len(tc.wantUntapped) || (len(untapped) == 1 && untapped[0] != tc.wantUntapped[0]) {
				t.Errorf("untapped %v, want %v (paid %+v)", untapped, tc.wantUntapped, item.Paid.Mana)
			}
			if tc.wantUntapped != nil && floating != 0 {
				t.Errorf("%d mana left floating, want none", floating)
			}
		})
	}
}
