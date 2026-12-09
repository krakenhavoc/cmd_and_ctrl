package testsds

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// TestStrionicResonatorCopiesEdeasStealWithANewTarget is #6523's
// acceptance, on the engine. Edea, Possessed Sorceress's
// beginning-of-combat steal is a triggered ability its controller
// controls, so Strionic Resonator can name it on the stack. The legal
// move says it answers the trigger now (answers_now, which is what stops
// the client's own-stack auto-pass), and the copy takes a second creature
// with a new target (CR 707.10c).
func TestStrionicResonatorCopiesEdeasStealWithANewTarget(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	e2PushEdea(g, me.ID)
	res := effectstest.PushCatalogPermanent(g, me.ID, "Strionic Resonator", "Artifact", effectstest.StrionicResonatorOracle, false)
	first := effectstest.CtrlPushCreature(g, opp.ID, "First Bear")
	second := effectstest.CtrlPushCreature(g, opp.ID, "Second Bear")

	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.PickCard(t, g, me.ID, first)
	steal := effectstest.AcItemOnStack(g, "Edea, Possessed Sorceress — gain control")
	if steal == nil {
		t.Fatal("Edea's steal trigger is not on the stack")
	}
	if steal.Kind != game.StackItemTriggered || steal.Controller != me.ID {
		t.Fatalf("the steal is a triggered ability Edea's controller controls: %+v", steal)
	}
	offered := effectstest.AcLegalAbilityTargets(g, me.ID, effectstest.StrionicResonatorOracle, 0)
	if !offered[steal.ID] {
		t.Fatal("Strionic Resonator cannot target Edea's steal trigger")
	}

	// The move the client sees: the Resonator aimed at the steal, which
	// the server says answers it now.
	effectstest.FloatForTest(g, me, "CC")
	var found bool
	for _, m := range legal.EnumerateFor(g, me.ID) {
		if m.Source != res || m.Kind != legal.KindActivate || !strings.Contains(string(m.Params), steal.ID.String()) {
			continue
		}
		found = true
		if m.AnswersNow == nil || !*m.AnswersNow {
			t.Errorf("the Resonator move on your own steal trigger must carry answers_now true: %+v", m.AnswersNow)
		}
	}
	if !found {
		t.Fatal("no Strionic Resonator move targets Edea's steal trigger")
	}

	if err := g.ActivateCatalogAbility(me.ID, res, 0, game.ActivateAbilityParams{
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: steal.ID}},
	}); err != nil {
		t.Fatalf("ActivateCatalogAbility: %v", err)
	}
	// Pass until the Resonator resolves and offers new targets for the copy.
	for i := 0; i < 16 && effectstest.LatestPickTarget(g, me.ID) == nil; i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority %d: %v", i, err)
		}
	}
	prompt := effectstest.LatestPickTarget(g, me.ID)
	if prompt == nil {
		t.Fatal("the copy offered no new target (CR 707.10c)")
	}
	if !effectstest.HasID(prompt.PickTargetCards, second) {
		t.Fatalf("the copy's new target must be able to name the second creature: %v", prompt.PickTargetCards)
	}
	if err := g.ResolvePickTargets(prompt.ID, me.ID, []game.TargetRef{{Kind: game.TargetCard, ID: second}}); err != nil {
		t.Fatalf("ResolvePickTargets: %v", err)
	}
	cp := effectstest.AcCopyOnStack(g)
	if cp == nil {
		t.Fatal("no copy of the steal on the stack")
	}
	if len(cp.Targets) != 1 || cp.Targets[0].ID != second {
		t.Fatalf("the copy kept the old target: %+v", cp.Targets)
	}

	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{first, second} {
		if got := effectstest.ControllerOf(t, g, id); got != me.ID {
			t.Errorf("creature %s controlled by %s after the steal and its copy, want %s", id, got, me.ID)
		}
	}
}
