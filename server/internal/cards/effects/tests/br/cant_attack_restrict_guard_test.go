package testsbr

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// cant_attack_restrict_guard_test.go is #6861's guard, a source scan in
// the style of x_matters_guard_test.go. A row or spell whose effect is
// "target creature can't attack (or can't attack or block) this turn"
// (NemTargetRestrictedThisTurn with game.CantAttack or
// game.CantAttackOrBlock) is played before attackers are declared, so it
// declares game.AnswerRestrict: ADR 0009's amendment matches restrict at
// an opponent's upkeep, and smart auto-pass stops there. Undeclared, it
// held the pass only where "can't attack" does nothing any more (an
// opponent's end step, or combat after attackers are declared).
func TestCantAttackRowsDeclareRestrict(t *testing.T) {
	root := filepath.Join("..", "..", "cards")
	var scanned int
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		s := string(src)
		if !strings.Contains(s, "NemTargetRestrictedThisTurn(game.CantAttack,") &&
			!strings.Contains(s, "NemTargetRestrictedThisTurn(game.CantAttackOrBlock,") {
			return nil
		}
		scanned++
		if !strings.Contains(s, "game.AnswerRestrict") {
			t.Errorf("%s: a \"target creature can't attack this turn\" effect with no game.AnswerRestrict declaration (#6861)", filepath.Base(path))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if scanned < 6 {
		t.Fatalf("scanned %d files, want at least the six #6861 named: the scan lost its root", scanned)
	}
}
