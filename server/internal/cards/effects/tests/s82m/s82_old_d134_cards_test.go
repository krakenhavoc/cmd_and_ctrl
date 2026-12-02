package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d134_cards_test.go — Mystery Booster 2 playtest cards, gap batch d134
// (#5465). Every test plays the real catalog entry through the engine.

const oldD134LifeningElemental = "8ac13b2c-845e-4c49-9a8c-2cfcc69dc0d4"

func TestOldD134CardsAreRegisteredAndWhole(t *testing.T) {
	for oracle, name := range map[string]string{
		oldD134LifeningElemental: "Lifening Elemental",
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

func TestOldD134LifeningElementalIsALifelinkCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	id := effectstest.B12Push(g, me.ID, "Lifening Elemental", "Creature — Vampire Elemental", oldD134LifeningElemental, 4, 6)
	if !effectstest.HasKeywordOnBattlefield(t, g, id, "lifelink") {
		t.Error("Lifening Elemental has no lifelink")
	}
}

// oldD134Bolt casts Lightning Bolt at the opponent, splicing Lifening Elemental
// onto it when `splice`, and settles it. It answers the caster's life change.
func oldD134Bolt(t *testing.T, splice bool) (gained int) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bolt := effectstest.HandCardFull(me, "Lightning Bolt", "Instant", "{R}", effectstest.LightningBoltOracle, []string{"R"})
	var splices []uuid.UUID
	pool := "{R}"
	if splice {
		splices = append(splices, effectstest.HandCardFull(me, "Lifening Elemental", "Creature — Vampire Elemental", "{5}{B}", oldD134LifeningElemental, []string{"B"}))
		pool = "{R}{C}{B}"
	}
	if err := g.AddManaForEffect(me.ID, uuid.Nil, pool); err != nil {
		t.Fatal(err)
	}
	before, oppBefore := me.Life, opp.Life
	err := g.CastSpell(me.ID, bolt, game.CastSpellParams{
		Strict: true, Splices: splices,
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}},
	})
	if err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != oppBefore-3 {
		t.Fatalf("the bolt dealt %d, want 3", oppBefore-opp.Life)
	}
	return me.Life - before
}

func TestOldD134SplicedLifelinkGainsLifeFromTheSpellsDamage(t *testing.T) {
	if got := oldD134Bolt(t, true); got != 3 {
		t.Errorf("a Lightning Bolt with Lifening Elemental spliced gained %d life, want 3", got)
	}
}

func TestOldD134AnUnsplicedBoltGainsNoLife(t *testing.T) {
	if got := oldD134Bolt(t, false); got != 0 {
		t.Errorf("a plain Lightning Bolt gained %d life, want 0", got)
	}
}
