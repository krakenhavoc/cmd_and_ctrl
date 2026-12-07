package testsu

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const waystonesGuidanceOracle = "d2b9d1a7-0a41-4635-86dd-5ceb1522ce54"

func TestWaystonesGuidanceIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(waystonesGuidanceOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("registered=%v completeness=%v caveats=%v", ok, spec.Completeness, spec.Caveats)
	}
}

func waystonesWarriors(g *game.Game, me uuid.UUID) []game.Card {
	var out []game.Card
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Warrior" && c.Controller == me {
			out = append(out, c)
		}
	}
	return out
}

// The first creature spell gains mobilize 1 and the creature keeps it; the
// second creature spell that turn gains nothing. The Warrior is an attacking
// token, so it gets +1/+0.
func TestWaystonesGuidanceFirstCreatureSpellGainsMobilize(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	effectstest.B12Push(g, me.ID, "Waystone's Guidance", "Enchantment", waystonesGuidanceOracle, 0, 0)
	effectstest.AdvanceToMain(t, g)
	first := effectstest.CastCatalogSpell(t, g, "Grizzly Bears", "Creature — Bear", effectstest.SocB7GrizzlyBearsOracle, nil)
	if effectstest.TriggerOnStack(g, effectstest.FindBattlefieldByName(g, "Waystone's Guidance")) == nil {
		t.Fatal("the first creature spell did not trigger it")
	}
	effectstest.PassUntilOnBattlefield(t, g, first)
	second := effectstest.CastCatalogSpell(t, g, "Grizzly Bears", "Creature — Bear", effectstest.SocB7GrizzlyBearsOracle, nil)
	if effectstest.TriggerOnStack(g, effectstest.FindBattlefieldByName(g, "Waystone's Guidance")) != nil {
		t.Fatal("the second creature spell triggered it")
	}
	effectstest.PassUntilOnBattlefield(t, g, second)

	nextTurnOfMine(t, g)
	effectstest.DeclareAttack(t, g, opp.ID, first, second)
	effectstest.PassPriorityAroundTable(t, g)
	for c := effectstest.LatestChoiceOfKind(g, game.PendingChoicePayAmount); c != nil; c = effectstest.LatestChoiceOfKind(g, game.PendingChoicePayAmount) {
		if err := g.ResolvePayAmount(c.ID, me.ID, c.PayAmount.Max); err != nil {
			t.Fatalf("place the Warrior: %v", err)
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	ws := waystonesWarriors(g, me.ID)
	if len(ws) != 1 {
		t.Fatalf("%d Warriors, want 1 (only the first Bears has mobilize 1)", len(ws))
	}
	if p, _ := effectstest.PtOf(t, g, ws[0].InstanceID); p != 2 {
		t.Errorf("the attacking Warrior token has power %d, want 2", p)
	}
	base, _ := g.LookupCardForEffect(first)
	if p, _ := effectstest.PtOf(t, g, first); p != base.Power {
		t.Errorf("an attacking nontoken creature got the bonus: power %d, printed %d", p, base.Power)
	}
}

func nextTurnOfMine(t *testing.T, g *game.Game) {
	t.Helper()
	seat := g.Turn.ActiveSeat
	effectstest.AdvanceToMainOf(t, g, (seat+1)%len(g.Seats))
	effectstest.AdvanceToMainOf(t, g, seat)
}
