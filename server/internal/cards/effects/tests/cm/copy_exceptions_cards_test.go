package testscm

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// copy_exceptions_cards_test.go — S8-23 (#6479): copy effects with an
// exception. Every copy is made through the engine's own paths.

const (
	copyExInchblade = "d0ba1cd8-f81f-47a5-bcdc-4af918bfabfa"
	copyExLotus     = "446a4d60-fb4e-4f43-a34c-3c4fa34608a8"
)

func TestCopyExceptionCardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		copyExInchblade: "Inchblade Companion",
		copyExLotus:     "Mirrored Lotus",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// --- Inchblade Companion -----------------------------------------------

func copyExAttachRow(t *testing.T, oracle string) int {
	t.Helper()
	for i, ab := range game.ActivatedAbilitiesForCard(game.Card{OracleID: oracle}) {
		if strings.HasSuffix(ab.Label, "(attach)") {
			return i
		}
	}
	t.Fatalf("%s has no attach row", oracle)
	return -1
}

func copyExNamed(g *game.Game, name string, tokens bool) []game.Card {
	var out []game.Card
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Name == name && c.IsToken() == tokens {
			out = append(out, c)
		}
	}
	return out
}

func TestInchbladeCompanionCopiesItselfWithoutTheCopyAbility(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.SeedBear(g, me.ID)
	bear2 := effectstest.SeedBear(g, me.ID)
	blade := effectstest.B12Push(g, me.ID, "Inchblade Companion", "Artifact Creature — Equipment Insect", copyExInchblade, 1, 1)
	row := copyExAttachRow(t, copyExInchblade)
	if err := g.ActivateCatalogAbility(me.ID, blade, row, game.ActivateAbilityParams{
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}},
	}); err != nil {
		t.Fatalf("reconfigure: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	tokens := copyExNamed(g, "Inchblade Companion", true)
	if len(tokens) != 1 {
		t.Fatalf("%d token copies, want 1", len(tokens))
	}
	tok := tokens[0]
	if n := len(game.TriggersForCard(tok)); n != 0 {
		t.Errorf("the token copy has %d triggered abilities, want none", n)
	}
	if len(game.TriggersForCard(copyExNamed(g, "Inchblade Companion", false)[0])) != 1 {
		t.Error("the original lost its trigger")
	}
	// The token is still an Inchblade: it reconfigures, and attaching it
	// makes no further copy.
	if err := g.ActivateCatalogAbility(me.ID, tok.InstanceID, row, game.ActivateAbilityParams{
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear2}},
	}); err != nil {
		t.Fatalf("the token reconfigures: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(copyExNamed(g, "Inchblade Companion", true)); n != 1 {
		t.Errorf("attaching the token made copies: %d tokens", n)
	}
	if p, tough := effectstest.PtOf(t, g, bear2); p != 3 || tough != 3 {
		t.Errorf("the bear under the token is %d/%d, want 3/3", p, tough)
	}
	_ = uuid.Nil
}

// --- Mirrored Lotus ----------------------------------------------------

func copyExAnswer(t *testing.T, g *game.Game, chooser uuid.UUID, label string) {
	t.Helper()
	c := effectstest.LatestOptionPickFor(g, chooser)
	if c == nil {
		t.Fatalf("no question for %s: %+v", chooser, g.PendingChoices)
	}
	for i, o := range c.PickOptions {
		if strings.HasPrefix(o.Label, label) {
			if err := g.ResolveOptionPick(c.ID, chooser, i); err != nil {
				t.Fatal(err)
			}
			return
		}
	}
	t.Fatalf("%q is not offered: %+v", label, c.PickOptions)
}

func TestMirroredLotusReflectGivesEachPayerACopyThatDoesNotReflect(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, b, c, d := g.Seats[0], g.Seats[1], g.Seats[2], g.Seats[3]
	effectstest.B12PlayFromHand(t, g, "Mirrored Lotus", "Artifact", copyExLotus, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	copyExAnswer(t, g, b.ID, "Pay")
	copyExAnswer(t, g, c.ID, "Don't")
	copyExAnswer(t, g, d.ID, "Pay")
	for i := 0; i < 4; i++ {
		effectstest.PassPriorityAroundTable(t, g)
	}
	for _, p := range g.Seats {
		if q := effectstest.LatestOptionPickFor(g, p.ID); q != nil {
			t.Fatalf("a token copy reflected: %s is asked %q", p.Name, q.Reason)
		}
	}
	owners := map[uuid.UUID]int{}
	for _, tok := range copyExNamed(g, "Mirrored Lotus", true) {
		owners[tok.Controller]++
	}
	if owners[b.ID] != 1 || owners[d.ID] != 1 || owners[c.ID] != 0 || owners[me.ID] != 0 {
		t.Errorf("token copies by controller: %v (b %s, c %s, d %s)", owners, b.ID, c.ID, d.ID)
	}
	if n := len(copyExNamed(g, "Mirrored Lotus", false)); n != 1 {
		t.Errorf("%d original Lotuses, want 1", n)
	}
}
