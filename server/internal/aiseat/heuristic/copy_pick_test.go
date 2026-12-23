package heuristic

import (
	"encoding/json"
	"strings"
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

// TestCopyOfAZeroBodyIsWorthNothing pins #7286 (data28, mixed 55601 A
// T5): Satya's copy went to Walking Ballista, whose 1/1 is one +1/+1
// counter, so the copy enters as a 0/0 and dies (CR 704.5f). The
// judged22 Satya board stands in, with Ledger Shredder made a Ballista.
func TestCopyOfAZeroBodyIsWorthNothing(t *testing.T) {
	value := func(cfg Config) (ballista, wurmcoil float64) {
		in := loadStrengthPosition(t, "judged-727b229f-1458-s3")
		p := NewWithConfig(cfg)
		st := p.newState(in)
		for i := range in.Moves {
			m := in.Moves[i]
			switch {
			case strings.Contains(m.Label, "Ledger Shredder"):
				var cp choiceParams
				if err := json.Unmarshal(m.Params, &cp); err != nil {
					t.Fatal(err)
				}
				tgs := cp.Targets
				if cp.Target != nil {
					tgs = append(tgs, *cp.Target)
				}
				if len(tgs) == 0 {
					t.Fatal("the Ledger Shredder move names no target")
				}
				for _, tg := range tgs {
					if c := st.bf[tg.ID]; c != nil {
						c.Name, c.Power, c.Toughness = "Walking Ballista", 1, 1
						c.Counters = map[string]int{"+1/+1": 1}
						c.Abilities = nil
					}
				}
				ballista, _ = p.valueOfChoice(st, m)
			case strings.Contains(m.Label, "Wurmcoil Engine"):
				wurmcoil, _ = p.valueOfChoice(st, m)
			}
		}
		return ballista, wurmcoil
	}
	on := DefaultConfig()
	b, w := value(on)
	if b != on.OwnPermanentTarget {
		t.Errorf("on: the 0/0 copy is worth %.3f, want the flat %.3f", b, on.OwnPermanentTarget)
	}
	if w <= b {
		t.Errorf("on: Wurmcoil's copy %.3f is not above the 0/0's %.3f", w, b)
	}
	off := DefaultConfig()
	off.CopyPickSeesToughness = false
	if b, _ := value(off); b <= off.OwnPermanentTarget {
		t.Errorf("off: the 0/0 copy is worth %.3f, want a body above %.3f", b, off.OwnPermanentTarget)
	}
}
