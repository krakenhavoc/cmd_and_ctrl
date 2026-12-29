package heuristic

import (
	"context"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
)

// attack_tax_held_internal_test.go pins #8101's Config.AttackTaxKeepsRemoval
// (attack_tax_held.go) on data84's seed 8484302, round 9: heads-up behind
// Summon: Yojimbo's {2} attack tax, Evolution Sage already attacking and
// three mana left, Yuma's {2} would strand the Beast Within held for the
// opponent's turn.

const attackTaxHeldPos = "judged-fa8d0f6a-1607-s3"

func taxHeldDecision(t *testing.T, cfg Config, in aiseat.Input) (string, string) {
	t.Helper()
	d, err := NewWithConfig(cfg).Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	return in.Moves[d.Index].Label, d.Reason
}

func TestAnAttackTaxKeepsTheHeldRemovalsMana(t *testing.T) {
	in := loadStrengthPosition(t, attackTaxHeldPos)
	off := DefaultConfig()
	off.AttackTaxKeepsRemoval = false
	// The swing's model would otherwise see the gang that kills Yuma
	// (gang_without_survivor.go, #9786) and keep it home on its own.
	off.GangWithoutSurvivor = false
	if got, why := taxHeldDecision(t, off, in); !strings.HasPrefix(got, "Attack heuristic2 with Yuma") {
		t.Fatalf("switch off: chose %q (%s); the position no longer shows the miss", got, why)
	}
	if got, why := taxHeldDecision(t, DefaultConfig(), in); strings.HasPrefix(got, "Attack ") {
		t.Errorf("switch on: chose %q (%s); want no taxed attack that strands Beast Within", got, why)
	}
	if !DefaultConfig().AttackTaxKeepsRemoval || BaselineConfig().AttackTaxKeepsRemoval {
		t.Error("the switch is on in DefaultConfig and off in BaselineConfig")
	}
}

// Every {2} left to declare strands Beast Within, so each is charged half
// its best pick, the Yojimbo; off, nothing is charged.
func TestAnAttackTaxIsChargedTheHoldItStrands(t *testing.T) {
	in := loadStrengthPosition(t, attackTaxHeldPos)
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	for _, m := range in.Moves {
		if strings.HasPrefix(m.Label, "Attack heuristic2 with Yuma") {
			if k, name := p.attackTaxHeldCost(st, m); k < 3 || name != "Beast Within" {
				t.Errorf("Yuma's tax: charged %.2f for %q; want Beast Within's hold", k, name)
			}
			off := DefaultConfig()
			off.AttackTaxKeepsRemoval = false
			q := NewWithConfig(off)
			if k, _ := q.attackTaxHeldCost(q.newState(in), m); k != 0 {
				t.Errorf("switch off: charged %.2f", k)
			}
		}
	}
}
