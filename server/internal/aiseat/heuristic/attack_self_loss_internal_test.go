package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
)

// attack_self_loss_internal_test.go is #10396 (attack_self_loss.go):
// judged162's seed 16240000, round 11, seq 1910. On 1 life, Demonic
// Covenant's attack trigger kills the bot if a Demon attacks; the other
// five creatures are a kill without them. The window is the strength
// position, its Covenant row carrying the purpose the catalog declares.
const covenantDemonAttack = "Attack heuristic3 with Demon"

func covenantWindow(t *testing.T) aiseat.Input {
	t.Helper()
	return loadTestdataInput(t, "../suite/testdata/strength/judged-adaec458-1910-s0.json.gz")
}

func TestNoAttackerWhoseOwnTriggerKillsTheBot(t *testing.T) {
	in := covenantWindow(t)
	got := decideLabel(t, DefaultConfig(), in)
	t.Logf("on: %s", got)
	if got == covenantDemonAttack {
		t.Errorf("chose %q on 1 life under the bot's own Demonic Covenant", got)
	}
	off := DefaultConfig()
	off.AttackRowConditions = false
	if got := decideLabel(t, off, in); got != covenantDemonAttack {
		t.Errorf("AttackRowConditions off chose %q, want the logged %q", got, covenantDemonAttack)
	}
}

// The whole declaration: each next attacker is asked with the ones before
// it declared, and no Demon is ever sent; every non-Demon is.
func TestTheCovenantKillGoesInWithoutTheDemons(t *testing.T) {
	in := covenantWindow(t)
	p := NewWithConfig(DefaultConfig())
	declared := map[string]bool{}
	for onlyDemons := false; !onlyDemons; {
		d, err := p.Decide(t.Context(), in)
		if err != nil {
			t.Fatal(err)
		}
		m := in.Moves[d.Index]
		if m.Label == covenantDemonAttack {
			t.Fatalf("declared a Demon after %v (%s)", declared, d.Reason)
		}
		ap := decode[attackParams](m.Params)
		declared[m.Label] = true
		for i := range in.View.Battlefield.Cards {
			if c := &in.View.Battlefield.Cards[i]; c.InstanceID == ap.Attacker {
				c.AttackingTarget = ap.Target
				c.Tapped = true
			}
		}
		var rest = in.Moves[:0:0]
		onlyDemons = true
		for _, o := range in.Moves {
			if decode[attackParams](o.Params).Attacker != ap.Attacker {
				rest = append(rest, o)
				onlyDemons = onlyDemons && o.Label == covenantDemonAttack
			}
		}
		in.Moves = rest
	}
	if len(declared) != 5 {
		t.Errorf("declared %v, want the five non-Demons", declared)
	}
}

// A seat with life to spare sends its Demons as before.
func TestCovenantDemonsAttackWithLifeToSpare(t *testing.T) {
	in := covenantWindow(t)
	for i := range in.View.Seats {
		if in.View.Seats[i].ID == in.Seat.String() {
			in.View.Seats[i].Life = 10
		}
	}
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	kept, _ := p.selfLossSafeMoves(st, in.Moves)
	if len(kept) != len(in.Moves) {
		t.Errorf("on 10 life kept %d of %d attacks, want all", len(kept), len(in.Moves))
	}
}
