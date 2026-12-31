package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
)

// held_attacker_pick_internal_test.go pins #10382 on look49's window:
// seed 474701206 (curated table 2, mono-green-stompy, mono-white-weenie,
// boros-voltron, wubrg-dragons, game 7), round 8, declare attackers, seq
// 1293. wubrg-dragons is on 12 life with The Ur-Dragon (10/10) and
// Jegantha (5/5) untapped and Beast Within in hand; mono-white-weenie
// attacks it for 19 with nine creatures. Develop cast Beast Within at a
// 3/3 Cat (+28.13), with Arahbo, the First Fang (+36.16) held because
// Jegantha holds it (#10335).

const (
	beastAtArahbo = "Cast Beast Within targeting Arahbo, the First Fang"
	beastAtCat    = "Cast Beast Within targeting Cat"
)

func look49Window(t *testing.T) aiseat.Input {
	t.Helper()
	return loadWindow(t, "look49-beast-within-cat")
}

// TestBeastWithinGoesAtArahbo: after the bot's best blocks either kill
// leaves 9 coming, so the card goes at its best held pick.
func TestBeastWithinGoesAtArahbo(t *testing.T) {
	in := look49Window(t)
	if got := decideLabel(t, DefaultConfig(), in); got != beastAtArahbo {
		t.Errorf("chose %q, want %q", got, beastAtArahbo)
	}
}

// TestHeldAttackerPickOnTheWindow: the Cat's cast is released and moves
// to Arahbo's; the damage after the best blocks is the same either way.
func TestHeldAttackerPickOnTheWindow(t *testing.T) {
	in := look49Window(t)
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	arahbo := cardNamed(t, st, "Arahbo, the First Fang")
	if !st.heldAttackers()[arahbo.InstanceID] {
		t.Fatal("Arahbo is not held by the bot's blockers; the window no longer shows #10335's hold")
	}
	cat := -1
	for i, m := range in.Moves {
		if m.Label == beastAtCat && !p.holdsRemoval(st, m) {
			cat = i
			break
		}
	}
	if cat < 0 {
		t.Fatal("no released Beast Within at an attacking Cat")
	}
	moved := p.atBestPick
	p.noteHeldPicks(st, in.Moves)
	st.generalVals = make([]float64, len(in.Moves))
	for i, m := range in.Moves {
		st.generalVals[i], _ = p.valueOf(st, m)
	}
	if _, ok := p.bestPickOf(st, in.Moves[cat], st.generalVals[cat]); ok {
		t.Fatal("bestPickOf already moves the cast; the test no longer shows the difference")
	}
	d, _ := moved(st, in.Moves, aiseat.Decision{Index: cat}, nil)
	if got := in.Moves[d.Index].Label; got != beastAtArahbo {
		t.Errorf("atBestPick moved the Cat's cast to %q, want %q", got, beastAtArahbo)
	}
	if with, without := st.bestBlockedDamage(map[string]bool{arahbo.InstanceID: true}), st.bestBlockedDamage(map[string]bool{decode[castParams](in.Moves[cat].Params).Targets[0].ID: true}); with != 9 || without != 9 {
		t.Errorf("damage after the best blocks: %d without Arahbo, %d without the Cat; want 9 and 9", with, without)
	}
}

// TestHeldAttackerPickStopsLess: give the released Cat menace, so one
// blocker can't take it. Arahbo's kill then frees Jegantha for a 2/2
// Human only (10 coming), the Cat's kill leaves 9: the cast stays off
// Arahbo.
func TestHeldAttackerPickStopsLess(t *testing.T) {
	in := look49Window(t)
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	for i := range in.View.Battlefield.Cards {
		c := &in.View.Battlefield.Cards[i]
		if c.Name == "Cat" && c.Power == 3 && c.AttackingTarget == st.me {
			c.Abilities = append(c.Abilities, "menace")
		}
	}
	if got := decideLabel(t, DefaultConfig(), in); got == beastAtArahbo {
		t.Errorf("chose %q with the Cat unblockable by one creature; Arahbo's kill stops less", got)
	}
}
