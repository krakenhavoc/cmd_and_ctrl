package game

import (
	"testing"

	"github.com/google/uuid"
)

// mana_amount_options_test.go — #7368. Tundra Fumarole added its mana
// with ManaN(n, "{C}") and Koth of the Hammer's −2 with ManaN(n, "{R}").
// slotsFromAmount copied the braced option into the slot, so the pool
// held tokens of colour "{C}": counted by the pool's total (the move
// list offered a cast), spent by no cost symbol (the payment refused
// it), and the bot proposed the same cast for ever (seed 90707 stalled
// at turn 6 with two {C} from Tundra Fumarole floating beside Reliquary
// Tower and Burnished Hart {3} in hand).

func addAmountManaForTest(t *testing.T, g *Game, p *Player, option string, n int) {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.AddManaWithOptionsForEffect(p.ID, uuid.New(), "", AddManaOptions{
			Amount: ManaAmount{Options: []string{option}, N: n},
			Riders: []ManaSpendRider{{Kind: ManaRiderKeepUntilEndOfTurn}},
		}); err != nil {
			t.Fatalf("add %d %s: %v", n, option, err)
		}
	})
}

func TestBracedAmountOptionMintsSpendableColorless(t *testing.T) {
	g, p := fallbackTable(t)
	tower := pushPlannerSource(g, p, "Reliquary Tower", "Land", "", tapAbility("{C}"))
	addAmountManaForTest(t, g, p, "{C}", 2)
	for _, u := range p.ManaPool.Units() {
		if u.Color != "C" {
			t.Fatalf("pool token colour %q, want C: %v", u.Color, p.ManaPool)
		}
	}
	if err := castAutoTapped(g, p, "{3}"); err != nil {
		t.Fatalf("{3} from two floating {C} and Reliquary Tower: %v", err)
	}
	if !tappedForTest(g, tower) {
		t.Error("Reliquary Tower was not tapped for the third mana")
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana left floating, want 0: %v", n, p.ManaPool)
	}
}

func TestBracedAmountOptionMintsSpendableRed(t *testing.T) {
	g, p := fallbackTable(t)
	addAmountManaForTest(t, g, p, "{R}", 2)
	if err := castAutoTapped(g, p, "{R}{R}"); err != nil {
		t.Fatalf("{R}{R} from Koth's two floating {R}: %v", err)
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana left floating, want 0: %v", n, p.ManaPool)
	}
}

// Guard: the bare form every other caller uses is unchanged.
func TestBareAmountOptionStillMintsItsColor(t *testing.T) {
	g, p := fallbackTable(t)
	addAmountManaForTest(t, g, p, "G", 1)
	if u := p.ManaPool.Units(); len(u) != 1 || u[0].Color != "G" {
		t.Fatalf("pool = %v, want one G", p.ManaPool)
	}
	if err := castAutoTapped(g, p, "{G}"); err != nil {
		t.Fatalf("{G} from a floating G: %v", err)
	}
}
