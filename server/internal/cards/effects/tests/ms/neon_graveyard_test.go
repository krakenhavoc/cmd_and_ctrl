package testsms

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	cardsn "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/n"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// neon_graveyard_test.go — S82 GAP9 seam S9-16 (#6479): a per-colour
// cast budget from the graveyard, and mana spent only on graveyard casts.

func neonBoard(t *testing.T) (*game.Game, *game.Player, game.Card) {
	t.Helper()
	g, plane := effectstest.NewPlaneGame(t, effectstest.PlaneFixture{Oracle: cardsn.NeonGraveyardOracle, Name: "Neon Graveyard", TypeLine: "Plane — Las Vegas"})
	effectstest.AdvanceToMain(t, g)
	return g, g.Seats[g.Turn.ActiveSeat], plane
}

func neonGrave(g *game.Game, p *game.Player, name, typeLine, cost string) uuid.UUID {
	return effectstest.PushToGraveyard(g, p, game.Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine, ManaCost: cost, Power: 1, Toughness: 1})
}

func neonCast(g *game.Game, p *game.Player, id uuid.UUID, permType string) error {
	return g.CastSpell(p.ID, id, game.CastSpellParams{FromZone: "graveyard", Strict: true, PermissionType: permType, AlternativeCost: game.AltCostKeyGrantedCost})
}

func TestNeonGraveyardIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(cardsn.NeonGraveyardOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("registered=%v completeness=%s caveats=%v", ok, spec.Completeness, spec.Caveats)
	}
}

// One spell of each colour: a red creature enters with a finality counter,
// a second red spell is refused, a white-blue spell spends the colour its
// caster names, and a colourless spell is never opened.
func TestNeonGraveyardOpensOneSpellOfEachColor(t *testing.T) {
	g, me, _ := neonBoard(t)
	red := neonGrave(g, me, "Red Goblin", "Creature — Goblin", "{R}")
	red2 := neonGrave(g, me, "Red Goblin Two", "Creature — Goblin", "{R}")
	gold := neonGrave(g, me, "Azorius Bird", "Creature — Bird", "{W}{U}")
	grey := neonGrave(g, me, "Grey Golem", "Artifact Creature — Golem", "{2}")
	effectstest.FloatMana(t, g, me, "{R}{R}{W}{U}{C}{C}")

	if err := neonCast(g, me, red, ""); err != nil {
		t.Fatalf("red creature from the graveyard: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(red) {
		t.Fatal("the red creature is not on the battlefield")
	}
	if n := effectstest.CountersOn(g, red, game.CounterFinality); n != 1 {
		t.Errorf("%d finality counters, want 1", n)
	}
	if err := neonCast(g, me, red2, ""); err == nil {
		t.Error("a second red spell was cast from the graveyard")
	}
	if err := neonCast(g, me, grey, ""); err == nil {
		t.Error("a colourless spell was cast from the graveyard")
	}
	if err := neonCast(g, me, gold, ""); err == nil {
		t.Error("a white-blue spell was cast without naming the colour it spends")
	}
	if err := neonCast(g, me, gold, game.PermissionColorBlue); err != nil {
		t.Fatalf("white-blue spell spending blue: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	white := neonGrave(g, me, "White Cat", "Creature — Cat", "{W}")
	blue := neonGrave(g, me, "Blue Fish", "Creature — Fish", "{U}")
	effectstest.FloatMana(t, g, me, "{W}{U}")
	if err := neonCast(g, me, blue, ""); err == nil {
		t.Error("a blue spell was cast after blue was spent")
	}
	if err := neonCast(g, me, white, ""); err != nil {
		t.Errorf("white was left: %v", err)
	}
}

// A spell cast this way that would go to a graveyard is exiled, and the
// budget is closed on another player's turn.
func TestNeonGraveyardExilesTheSpellAndOnlyOnYourTurn(t *testing.T) {
	g, me, _ := neonBoard(t)
	sorcery := effectstest.PushToGraveyard(g, me, game.Card{InstanceID: uuid.New(), Name: "Red Thought", TypeLine: "Sorcery", ManaCost: "{R}"})
	effectstest.FloatMana(t, g, me, "{R}")
	if err := neonCast(g, me, sorcery, ""); err != nil {
		t.Fatalf("red sorcery: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(sorcery) || me.Graveyard.Contains(sorcery) {
		t.Errorf("the sorcery cast this way was not exiled instead of going to the graveyard (zone %v, stack %d)", effectstest.B12ZoneOf(g, sorcery), effectstest.StackLen(g))
	}

	other := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	theirs := neonGrave(g, other, "Their Goblin", "Creature — Goblin", "{R}")
	effectstest.FloatMana(t, g, other, "{R}")
	if err := neonCast(g, other, theirs, ""); err == nil {
		t.Error("a player cast from their graveyard on another player's turn")
	}
}

// Chaos adds {W}{U}{B}{R}{G} that pays for a graveyard cast and nothing else.
func TestNeonGraveyardChaosManaOnlyForGraveyardCasts(t *testing.T) {
	g, me, plane := neonBoard(t)
	g.WithWriteLock(func() { g.ChaosEnsuesForEffect(me.ID, plane.InstanceID) })
	effectstest.PassPriorityAroundTable(t, g)
	if n := me.ManaPool.Total(); n != 5 {
		t.Fatalf("%d mana after chaos, want 5", n)
	}
	inHand := effectstest.PushToHand(g, me.ID, "Hand Goblin", "Creature — Goblin")
	g.WithWriteLock(func() {
		for i := range me.Hand.Cards {
			if me.Hand.Cards[i].InstanceID == inHand {
				me.Hand.Cards[i].ManaCost = "{R}"
			}
		}
	})
	if err := g.CastSpell(me.ID, inHand, game.CastSpellParams{Strict: true}); err == nil {
		t.Error("the chaos mana paid for a spell cast from the hand")
	}
	// The chaos trigger resolved in the beginning of combat, so the
	// graveyard spell is an instant.
	red := effectstest.PushToGraveyard(g, me, game.Card{InstanceID: uuid.New(), Name: "Red Trick", TypeLine: "Instant", ManaCost: "{R}"})
	if err := neonCast(g, me, red, ""); err != nil {
		t.Fatalf("the chaos mana did not pay for a graveyard cast: %v (step %v stack %d)", err, g.Turn.Step, effectstest.StackLen(g))
	}
}
