package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// pickedLabel is the label of the move the policy chooses in a judged
// strength position.
func pickedLabel(t *testing.T, cfg Config, id string) string {
	t.Helper()
	in := loadStrengthPosition(t, id)
	p := NewWithConfig(cfg)
	st := p.newState(in)
	best, bestV := -1, 0.0
	for i, m := range in.Moves {
		v, _ := p.valueOfChoice(st, m)
		if best < 0 || v > bestV {
			best, bestV = i, v
		}
	}
	return in.Moves[best].Label
}

// TestSatyaCopiesWurmcoilNotLedgerShredder pins #3615 judged22's
// judged-727b229f-1458-s3: at 4 life, Satya, Aetherflux Genius's attack
// trigger copied Ledger Shredder, the first offer, over Wurmcoil Engine,
// whose copy is a 6/6 deathtouch lifelink attacker.
func TestSatyaCopiesWurmcoilNotLedgerShredder(t *testing.T) {
	const id = "judged-727b229f-1458-s3"
	const want = "up to one other target nontoken creature you control targeting Wurmcoil Engine"
	if got := pickedLabel(t, DefaultConfig(), id); got != want {
		t.Fatalf("with PriceTokenCopyPicks the copy went to %q, want %q", got, want)
	}
	off := DefaultConfig()
	off.PriceTokenCopyPicks = false
	if got := pickedLabel(t, off, id); got == want {
		t.Fatalf("without PriceTokenCopyPicks the copy still went to Wurmcoil Engine: the test shows nothing")
	}
}

// TestHazelCopiesTheSquirrelNotTheTreasure pins #3615 judged21's
// judged-b8c63973-1844-s3: Hazel of the Rootbloom's "a copy of target
// token you control, or two if it's a Squirrel" copied a Treasure over
// a Squirrel that makes two 3/3s.
func TestHazelCopiesTheSquirrelNotTheTreasure(t *testing.T) {
	const id = "judged-b8c63973-1844-s3"
	const want = "target token you control targeting Squirrel"
	if got := pickedLabel(t, DefaultConfig(), id); got != want {
		t.Fatalf("with PriceTokenCopyPicks Hazel copied %q, want %q", got, want)
	}
	off := DefaultConfig()
	off.PriceTokenCopyPicks = false
	if got := pickedLabel(t, off, id); got == want {
		t.Fatalf("without PriceTokenCopyPicks Hazel still copied the Squirrel: the test shows nothing")
	}
}

func TestCopyPickCountAndBody(t *testing.T) {
	squirrel := &protocol.CardView{Name: "Squirrel", TypeLine: "Token Creature — Squirrel", Power: 3, Toughness: 3}
	treasure := &protocol.CardView{Name: "Treasure", TypeLine: "Token Artifact — Treasure"}
	text := "target token you control hazel of the rootbloom — create a token that's a copy of target token you control, or two if it's a squirrel|step0"
	if !copyPickText(text) {
		t.Fatal("Hazel's wording is not read as a token copy")
	}
	if n := copyPickCount(text, squirrel); n != 2 {
		t.Fatalf("a Squirrel makes %d copies, want 2", n)
	}
	if n := copyPickCount(text, treasure); n != 1 {
		t.Fatalf("a Treasure makes %d copies, want 1", n)
	}
	if copyPickText("copy target instant or sorcery spell you control") {
		t.Fatal("a spell copy is read as a token copy")
	}
	grown := &protocol.CardView{Power: 5, Toughness: 5, Tapped: true, Counters: map[string]int{"+1/+1": 3}}
	b := copyBody(grown)
	if b.Power != 2 || b.Toughness != 2 || b.Tapped || len(b.Counters) != 0 {
		t.Fatalf("copy body %d/%d tapped=%v counters=%v, want an untapped 2/2 with no counters", b.Power, b.Toughness, b.Tapped, b.Counters)
	}
}
