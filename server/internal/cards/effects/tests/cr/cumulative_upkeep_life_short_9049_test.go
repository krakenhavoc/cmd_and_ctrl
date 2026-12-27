package testscr

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #9049: Morinfen's cumulative upkeep at three age counters costs 3 life.
// A player who can't pay it isn't asked; one who can, is.
func TestMorinfenUpkeepIsDeclinedForAPlayerWhoCantPayTheLife(t *testing.T) {
	for _, tc := range []struct {
		name     string
		life     int
		emperion bool
		decline  bool
	}{
		{"2 life", 2, false, true},
		{"3 life", 3, false, false},
		{"20 life under Platinum Emperion", 20, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			id := effectstest.B12Push(g, me.ID, "Morinfen", effectstest.WthHorrorType, effectstest.WthMorinfenOracle, 5, 4)
			for i := range g.Battlefield.Cards {
				if g.Battlefield.Cards[i].InstanceID == id {
					g.Battlefield.Cards[i].Counters = map[string]int{"age": 2}
				}
			}
			me.Life = tc.life
			if tc.emperion {
				effectstest.PushPermanentForTest(g, me.ID, "Platinum Emperion", effectstest.PlatinumEmperionOracle, "Artifact Creature — Golem")
			}
			effectstest.WalkToUpkeepOfSeat0(t, g)
			effectstest.PassPriorityAroundTable(t, g)
			if got := effectstest.AgeCountersOn(t, g, id); got != 3 {
				t.Fatalf("%d age counters, want 3", got)
			}
			if effectstest.LatestChoiceOfKind(g, game.PendingChoicePayUnless) == nil {
				t.Fatal("no upkeep prompt")
			}
			want := 0
			if tc.decline {
				want = 1
			}
			if n := effectstest.AutoAnswerAll(t, g); n != want {
				t.Fatalf("%d automatic answers, want %d", n, want)
			}
			if g.Battlefield.Contains(id) == tc.decline {
				t.Errorf("Morinfen on the battlefield = %v", !tc.decline)
			}
			if me.Life != tc.life {
				t.Errorf("life = %d, want %d: nothing was paid", me.Life, tc.life)
			}
		})
	}
}
