package testsa

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// autotap_tap129_kept_pool_treasure_test.go — tap129: own-pool's
// lands-before-kept-mana order (#9932) is for lands and other plain
// taps. It must not crack a Treasure to spare mana a static keeps:
// seed 1290302 turn 50, a Farseek {1}{G} with Savage Ventmaw's {G} kept
// until end of turn tapped Thought Vessel and cracked the Treasure, and
// the {G} was still floating.

func TestTap129KeptManaPaysBeforeATreasureIsCracked(t *testing.T) {
	cases := []struct {
		name   string
		floats []string
		lands  []string
		cost   string
		left   map[string]int
		lands0 int // lands left untapped
	}{
		{"{1}, R kept, a Treasure", []string{"{R}"}, nil, "{1}", map[string]int{}, 0},
		{"{1}{G}, G kept, a Forest and a Treasure", []string{"{G}"}, []string{"Forest"}, "{1}{G}", map[string]int{}, 0},
		{"{1}{R}, R kept, a Forest and a Treasure", []string{"{R}"}, []string{"Forest"}, "{1}{R}", map[string]int{}, 0},
		// The owner's rule still holds beside a Treasure: the lands pay
		// and the kept red stays.
		{"{1}{G}, R kept, two Forests and a Treasure", []string{"{R}"}, []string{"Forest", "Forest"}, "{1}{G}", map[string]int{"R": 1}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g, me := tap101Board(t, true)
			lands := ownPoolLands(g, me, tc.lands...)
			tr := effectstest.PushTreasure(g, me)
			tap101Float(t, g, me, tc.floats...)
			tap101Cast(t, g, me, tc.cost, ownPoolAuto)
			if !effectstest.OnBattlefieldByID(g, tr) {
				t.Fatal("the Treasure was cracked where the kept mana pays")
			}
			effectstest.MkWantPool(t, me, tc.left)
			if n := ownPoolUntapped(g, lands); n != tc.lands0 {
				t.Fatalf("untapped lands = %d, want %d", n, tc.lands0)
			}
		})
	}
}

// Guard: with no kept mana and nothing else, the Treasure still pays.
func TestTap129TreasureStillPaysWhenNothingElseDoes(t *testing.T) {
	g, me := tap101Board(t, true)
	tr := effectstest.PushTreasure(g, me)
	tap101Cast(t, g, me, "{1}", ownPoolAuto)
	if effectstest.OnBattlefieldByID(g, tr) {
		t.Fatal("{1} from a lone Treasure: the Treasure was kept and the cast unpaid")
	}
}
