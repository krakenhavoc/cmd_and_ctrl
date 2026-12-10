package testsu

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// xantcha_contains_multitudes_test.go — S82 seam S8-35 (#6479): Xantcha's
// chosen type and name, and her name-keyed pump, through the engine.

const xantchaMultitudesOracle = "0e3ddeea-2cb4-4b58-abdd-a95ec9608a96"

func xantchaMultitudesAnswerName(t *testing.T, g *game.Game, chooser uuid.UUID, name string) {
	t.Helper()
	c := effectstest.PendingOfKind(g, game.PendingChoiceCardName)
	if c == nil {
		t.Fatalf("no name prompt (answering %q)", name)
	}
	if err := g.ResolveCardNameChoice(c.ID, chooser, name); err != nil {
		t.Fatalf("name %q: %v", name, err)
	}
}

func TestXantchaIsTheChosenTypeAndNameAndPumpsThatName(t *testing.T) {
	spec, ok := effects.Lookup(xantchaMultitudesOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec: %+v", spec)
	}
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	x := effectstest.CastCatalogSpell(t, g, "Xantcha, Contains Multitudes", "Legendary Creature — Phyrexian", xantchaMultitudesOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerCreatureType(t, g, me.ID, "Elf")
	xantchaMultitudesAnswerName(t, g, me.ID, "Bob")

	var name string
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		if c := effectstest.FindBattlefieldCardForTest(g, x); c != nil {
			name = c.Effective().Name
		}
	})
	if name != "Bob" {
		t.Errorf("her name is %q, want Bob", name)
	}
	if subs := effectstest.EffectiveSubtypes(t, g, x); !slices.Contains(subs, "Elf") || slices.Contains(subs, "Phyrexian") {
		t.Errorf("her types are %v, want Elf only", subs)
	}

	push := func(owner uuid.UUID, n string) uuid.UUID {
		id := uuid.New()
		effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: id, Name: n, TypeLine: "Creature — Bear",
			Power: 2, Toughness: 2, Owner: owner, Controller: owner})
		return id
	}
	bob, oppBob, alice := push(me.ID, "Bob"), push(opp.ID, "Bob"), push(me.ID, "Alice")

	xBefore, _ := effectstest.EoeCDPT(t, g, x)
	effectstest.FillPoolColored(me, "B", 2)
	if err := g.ActivateCatalogAbility(me.ID, x, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	xantchaMultitudesAnswerName(t, g, me.ID, "bob")
	effectstest.AnswerOptionPick(t, g, me.ID, 1)

	for _, tc := range []struct {
		label  string
		id     uuid.UUID
		p      int
		menace bool
	}{
		{"Xantcha", x, xBefore + 1, true}, {"your Bob", bob, 3, true},
		{"an opponent's Bob", oppBob, 2, false}, {"Alice", alice, 2, false},
	} {
		p, _ := effectstest.EoeCDPT(t, g, tc.id)
		if p != tc.p || effectstest.P1g2HasKeyword(g, tc.id, "menace") != tc.menace {
			t.Errorf("%s: power %d menace %v, want %d %v", tc.label, p, effectstest.P1g2HasKeyword(g, tc.id, "menace"), tc.p, tc.menace)
		}
	}
}
