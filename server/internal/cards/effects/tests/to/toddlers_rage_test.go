package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const toddlersRageOracle = "d8c850fb-dfc9-4e56-b942-5d3803629d0d"

func TestToddlersRageIsRegisteredAndWhole(t *testing.T) {
	spec, ok := effects.Lookup(toddlersRageOracle)
	if !ok {
		t.Fatal("Toddler's Rage is not registered")
	}
	if spec.Name != "Toddler's Rage" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

// toddlersRageOn casts Toddler's Rage in the draw step (flash) on `host`.
func toddlersRageOn(t *testing.T, g *game.Game, host uuid.UUID) {
	t.Helper()
	if g.Turn.Step != game.StepDraw {
		t.Fatalf("setup: at %s, want the draw step", g.Turn.Step)
	}
	me := g.Seats[g.Turn.ActiveSeat]
	id := effectstest.PushCatalogHandCard(me, "Toddler's Rage", "Enchantment — Aura", toddlersRageOracle)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Targets: effectstest.CardRefs(host)}); err != nil {
		t.Fatalf("cast Toddler's Rage with flash in the draw step: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

func TestToddlersRageGivesPlusTwoPlusOneAndTantrum(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	host := effectstest.B12Creature(g, opp.ID, "Host", "Creature — Bear", 1, 1)
	toddlersRageOn(t, g, host)
	if p, tough := effectstest.EffectivePTOf(t, g, host); p != 3 || tough != 2 {
		t.Errorf("enchanted creature %d/%d, want 3/2", p, tough)
	}
	if !effectstest.HasKeywordOf(g, host, game.KeywordTantrum) {
		t.Error("the enchanted creature lacks tantrum")
	}
}

// Blocking, the tantrum creature assigns lethal damage to the attacker
// and the rest to the attacking player.
func TestToddlersRageBlockerTramplesOverToTheAttackingPlayer(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	host := effectstest.B12Creature(g, opp.ID, "Host", "Creature — Bear", 1, 1)
	toddlersRageOn(t, g, host)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.Pr7bAttack(t, g, opp.ID, bear)
	effectstest.Pr7bBlock(t, g, map[uuid.UUID]uuid.UUID{host: bear})
	life := me.Life
	effectstest.Pr7bDamageStep(t, g)
	if g.Battlefield.Contains(bear) {
		t.Error("the attacker survived lethal damage")
	}
	if got := life - me.Life; got != 1 {
		t.Errorf("the attacking player lost %d life, want 1 (3 power, 2 lethal to the 2/2)", got)
	}
}

// With no excess past lethal damage, nothing reaches the player.
func TestToddlersRageBlockerWithNoExcessHitsOnlyTheAttacker(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	host := effectstest.B12Creature(g, opp.ID, "Host", "Creature — Bear", 1, 1)
	toddlersRageOn(t, g, host)
	big := effectstest.B12Creature(g, me.ID, "Big", "Creature — Giant", 1, 5)
	effectstest.Pr7bAttack(t, g, opp.ID, big)
	effectstest.Pr7bBlock(t, g, map[uuid.UUID]uuid.UUID{host: big})
	life := me.Life
	effectstest.Pr7bDamageStep(t, g)
	if got := effectstest.DamageMarkedOn(g, big); got != 3 {
		t.Errorf("the attacker has %d damage, want all 3", got)
	}
	if me.Life != life {
		t.Errorf("the attacking player lost %d life, want none", life-me.Life)
	}
}

// Tantrum does nothing for an attacker: an attacking tantrum creature
// that is blocked deals all its damage to its blocker, without trample.
func TestToddlersRageTantrumDoesNothingOnAttack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	host := effectstest.B12Creature(g, me.ID, "Host", "Creature — Bear", 1, 1)
	toddlersRageOn(t, g, host)
	wall := effectstest.B12Creature(g, opp.ID, "Wall", "Creature — Wall", 0, 1)
	effectstest.Pr7bAttack(t, g, opp.ID, host)
	effectstest.Pr7bBlock(t, g, map[uuid.UUID]uuid.UUID{wall: host})
	life := opp.Life
	effectstest.Pr7bDamageStep(t, g)
	if opp.Life != life {
		t.Errorf("the defender lost %d life to an attacker with tantrum, want none", life-opp.Life)
	}
}
