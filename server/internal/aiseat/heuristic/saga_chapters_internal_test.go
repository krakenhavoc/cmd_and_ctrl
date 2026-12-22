package heuristic

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestLoranSkipsASagaWithChaptersSpent pins #6719's
// judged-b602e94c-920-s3: The Mending of Dominaria at lore 1 of 3 is worth
// its two chapters left, below an opponent's Guardian Project, a draw
// engine that stays.
func TestLoranSkipsASagaWithChaptersSpent(t *testing.T) {
	in := loadStrengthPosition(t, "judged-b602e94c-920-s3")
	pick := func(cfg Config) string {
		d, err := NewWithConfig(cfg).Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		return in.Moves[d.Index].Label
	}
	const saga = "target artifact or enchantment targeting The Mending of Dominaria"
	const project = "target artifact or enchantment targeting Guardian Project"
	if got := pick(DefaultConfig()); got != project {
		t.Errorf("picked %q, want %q", got, project)
	}
	off := DefaultConfig()
	off.PriceSagaChapters = false
	if got := pick(off); got != saga {
		t.Errorf("switch off: picked %q; the test no longer shows the difference (want %q)", got, saga)
	}
}

// TestSagaShareLeft reads the chapters a Saga has left from its lore.
func TestSagaShareLeft(t *testing.T) {
	in := loadStrengthPosition(t, "judged-b602e94c-920-s3")
	saga := bfCardNamed(t, in.View.Battlefield.Cards, "The Mending of Dominaria")
	for _, tc := range []struct {
		lore int
		want float64
	}{{0, 1}, {1, 2.0 / 3}, {2, 1.0 / 3}, {3, 0}} {
		c := *saga
		c.Counters = map[string]int{"lore": tc.lore}
		if got := sagaShareLeft(&c); got != tc.want {
			t.Errorf("lore %d: share %.3f, want %.3f", tc.lore, got, tc.want)
		}
	}
	creature := *saga
	creature.TypeLine = "Enchantment Creature — Saga Spirit"
	if got := sagaShareLeft(&creature); got != 1 {
		t.Errorf("a Saga creature keeps its whole price, got %.3f", got)
	}
	flips := *saga
	flips.Layout = "transform"
	if got := sagaShareLeft(&flips); got != 1 {
		t.Errorf("a Saga that transforms keeps its whole price, got %.3f", got)
	}
	project := bfCardNamed(t, in.View.Battlefield.Cards, "Guardian Project")
	if got := sagaShareLeft(project); got != 1 {
		t.Errorf("a non-Saga keeps its whole price, got %.3f", got)
	}
}

func bfCardNamed(t *testing.T, cards []protocol.CardView, name string) *protocol.CardView {
	t.Helper()
	for i := range cards {
		if cards[i].Name == name {
			return &cards[i]
		}
	}
	t.Fatalf("%s is not on the battlefield", name)
	return nil
}
