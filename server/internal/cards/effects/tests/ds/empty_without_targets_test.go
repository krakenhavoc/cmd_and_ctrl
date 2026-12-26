package testsds

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// empty_without_targets_test.go pins #8414 (#3615 judged86): Finale of
// Promise, whose two "up to one" clauses are its whole effect, declares
// EmptyWhen "without_targets", so the bot doesn't cast it with no
// target. In seed 8696205, round 5, it cast it for X=8 with only an
// enchantment in its graveyard. The declaration is refused off the card
// and on a card with a clause that must pick a target.
func TestFinaleOfPromiseDeclaresEmptyWithoutTargets(t *testing.T) {
	spec, ok := effects.Lookup("d6fafb50-9531-4fbf-bb1e-ebb4dd39281c")
	if !ok || spec.Name != "Finale of Promise" {
		t.Fatalf("spec = %q, %v", spec.Name, ok)
	}
	if spec.Purpose.EmptyWhen != game.EmptyWithoutTargets {
		t.Errorf("EmptyWhen = %q, want %q", spec.Purpose.EmptyWhen, game.EmptyWithoutTargets)
	}
	for i := 0; i < spec.Targets.ClauseCount(); i++ {
		if spec.Targets.Clause(i).Min != 0 {
			t.Errorf("clause %d has Min %d, want 0", i, spec.Targets.Clause(i).Min)
		}
	}
}

func TestEmptyWithoutTargetsIsRefusedWhereItCannotHold(t *testing.T) {
	p := game.Purpose{EmptyWhen: game.EmptyWithoutTargets}
	if msg := effectstest.Refusal(func() { effects.CheckPurpose("X", "ability 0", effects.PurposeOnActivated, p) }); !strings.Contains(msg, "#8414") {
		t.Errorf("on an activated row: refusal %q, want #8414's", msg)
	}
	effects.CheckPurpose("X", "card", effects.PurposeOnCard, p)
	for _, tc := range []struct {
		name string
		spec effects.Spec
	}{
		{"no target", effects.Spec{Name: "X", Purpose: p}},
		{"a clause that must pick", effects.Spec{Name: "X", Purpose: p, Targets: effects.Clauses(
			effects.TargetCardInGraveyard("up to one target instant card from your graveyard", effects.Instant(), effects.YouOwn()).WithCount(0, 1),
			effects.TargetCardInGraveyard("target sorcery card from your graveyard", effects.Sorcery(), effects.YouOwn()),
		)}},
	} {
		if msg := effectstest.Refusal(func() { effects.CheckSpecPurposes(tc.spec) }); !strings.Contains(msg, "#8414") {
			t.Errorf("%s: refusal %q, want #8414's", tc.name, msg)
		}
	}
}
