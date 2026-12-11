package presence

import (
	"testing"
	"time"
)

func TestBeatsCountForTheirWindows(t *testing.T) {
	now := time.Unix(1_000_000, 0)
	b := New()
	b.SetClock(func() time.Time { return now })

	if got := b.Seen("a"); got != Gone {
		t.Fatalf("no beat: %v, want Gone", got)
	}
	b.Beat("a", true)
	now = now.Add(VisibleFor - time.Second)
	if got := b.Seen("a"); got != OnSite {
		t.Fatalf("visible beat %v ago: %v, want OnSite", VisibleFor-time.Second, got)
	}
	now = now.Add(2 * time.Second)
	if got := b.Seen("a"); got != Gone {
		t.Fatalf("visible beat past its window with no hidden one: %v, want Gone", got)
	}

	b.Beat("a", false)
	now = now.Add(HiddenFor - time.Second)
	if got := b.Seen("a"); got != Idle {
		t.Fatalf("hidden beat inside its window: %v, want Idle", got)
	}
	// A visible tab wins over a hidden one.
	b.Beat("a", true)
	if got := b.Seen("a"); got != OnSite {
		t.Fatalf("visible and hidden tabs: %v, want OnSite", got)
	}
	now = now.Add(HiddenFor + time.Second)
	if got := b.Seen("a"); got != Gone {
		t.Fatalf("every beat past its window: %v, want Gone", got)
	}
}

func TestBeatsForgetAndPrune(t *testing.T) {
	now := time.Unix(1_000_000, 0)
	b := New()
	b.SetClock(func() time.Time { return now })
	b.Beat("a", true)
	b.Beat("b", false)
	b.Forget("a")
	if got := b.Seen("a"); got != Gone {
		t.Fatalf("forgotten: %v, want Gone", got)
	}
	many := b.SeenMany([]string{"a", "b", "c"})
	if len(many) != 1 || many["b"] != Idle {
		t.Fatalf("SeenMany = %v, want only b idle", many)
	}
	now = now.Add(HiddenFor + pruneEvery)
	b.Beat("c", true)
	if b.Len() != 1 {
		t.Fatalf("after prune the map holds %d people, want 1 (only c)", b.Len())
	}
	var nilBeats *Beats
	nilBeats.Beat("x", true)
	if nilBeats.Seen("x") != Gone {
		t.Fatal("a nil map should see nobody")
	}
}
