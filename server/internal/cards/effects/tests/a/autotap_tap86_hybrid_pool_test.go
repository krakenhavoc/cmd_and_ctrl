package testsa

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap86_hybrid_pool_test.go — tap86, #9323. tap84's leftovers on
// floating-mana boards (ADR 0118: the pool is spent first, the lands pay the
// rest):
//
//  1. Providence of Night's five hybrid pips: which pips the floating mana
//     pays decides what the lands must pay, and the first way the pool was
//     credited was taken whatever it left the held cards.
//  2. A generic pip paid from the pool when every floating colour is held:
//     the colour the untapped lands can still make goes first.

const (
	tap86ProvidenceOracle = "005354c1-7ee5-498d-87b7-b12cfb9ec12c"
	tap86DismemberOracle  = "fd74f8eb-0253-42dd-8277-186d4934da38"
)

// Providence of Night {W/U}{U/B}{B/R}{R/G}{G/W} from {R}{U} floating, four
// Plains, three Mountains and a Swamp, beside a held {1}{B}: the {U} pays the
// {U/B} and the {R} the {B/R} or {R/G}, so Plains and a Mountain pay the
// rest and the Swamp stays for the held card.
func TestProvidenceFloatingManaKeepsTheSwampForAHeldB(t *testing.T) {
	g, me, lands := tap84PoolBoard(t, "RU", "Plains", "Plains", "Plains", "Plains", "Mountain", "Mountain", "Mountain", "Swamp")
	held := effectstest.HandSpell(me, "Held Black Sorcery", "Sorcery", "{1}{B}")
	providence := effectstest.HandCardOf(g, me, "Providence of Night", "Legendary Creature — Vampire Noble", "{W/U}{U/B}{B/R}{R/G}{G/W}", tap86ProvidenceOracle)
	if err := g.CastSpell(me.ID, providence, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("Providence of Night: %v", err)
	}
	assertTapped(t, g, lands[7], false, "the Swamp")
	effectstest.ResolveTopOfStack(t, g)
	if err := g.CastSpell(me.ID, held, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("the held {1}{B} after Providence: %v", err)
	}
}

// Guard: with nothing held, Providence is still paid from the same board.
func TestProvidenceFloatingManaPaysWithNothingHeld(t *testing.T) {
	g, me, _ := tap84PoolBoard(t, "RU", "Plains", "Plains", "Plains", "Plains", "Mountain", "Mountain", "Mountain", "Swamp")
	providence := effectstest.HandCardOf(g, me, "Providence of Night", "Legendary Creature — Vampire Noble", "{W/U}{U/B}{B/R}{R/G}{G/W}", tap86ProvidenceOracle)
	if err := g.CastSpell(me.ID, providence, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("Providence of Night: %v", err)
	}
}

// Dismember {1}{B/P}{B/P} claiming one symbol, from {U}{W} floating beside a
// Swamp, an Island, a Forest and two Mountains, with a held {W}{U}: both
// floating colours are held, and the Island can make the {U} again while
// nothing makes {W}, so the {U} pays the {1}, the Swamp the {B/P}, and the
// {W} floats for the held card.
func TestDismemberGenericSpendsTheColourALandRemakes(t *testing.T) {
	g, me, _ := tap84PoolBoard(t, "UW", "Swamp", "Island", "Mountain", "Forest", "Mountain")
	held := effectstest.HandSpell(me, "Held Azorius Sorcery", "Sorcery", "{W}{U}")
	victim := effectstest.PushVanillaCreature(g, g.Seats[1].ID, "Bear", 2, 2)
	dismember := effectstest.HandCardOf(g, me, "Dismember", "Instant", "{1}{B/P}{B/P}", tap86DismemberOracle)
	if err := g.CastSpell(me.ID, dismember, game.CastSpellParams{Strict: true, AutoTap: true, PhyrexianLife: 1, Targets: effectstest.CardRefsOf(victim)}); err != nil {
		t.Fatalf("Dismember: %v", err)
	}
	if got := tap84Floating(g, me); got != "W" {
		t.Errorf("floating after Dismember = %q, want %q", got, "W")
	}
	effectstest.ResolveTopOfStack(t, g)
	if err := g.CastSpell(me.ID, held, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("the held {W}{U} after Dismember: %v", err)
	}
}

// Guard: with nothing held, the pool's generic pass keeps its own order
// (W before U), so the {U} floats.
func TestDismemberGenericSpendIsUnchangedWithNothingHeld(t *testing.T) {
	g, me, _ := tap84PoolBoard(t, "UW", "Swamp", "Island")
	victim := effectstest.PushVanillaCreature(g, g.Seats[1].ID, "Bear", 2, 2)
	dismember := effectstest.HandCardOf(g, me, "Dismember", "Instant", "{1}{B/P}{B/P}", tap86DismemberOracle)
	if err := g.CastSpell(me.ID, dismember, game.CastSpellParams{Strict: true, AutoTap: true, PhyrexianLife: 1, Targets: effectstest.CardRefsOf(victim)}); err != nil {
		t.Fatalf("Dismember: %v", err)
	}
	if got := tap84Floating(g, me); got != "U" {
		t.Errorf("floating after Dismember = %q, want %q", got, "U")
	}
}

// Oona's Gatewarden {U/B} from {B}{U} floating beside a Mountain, a Plains,
// an Island and a Mountain, with a held {U}{B}: both floating colours are
// held, the Island makes the {U} again and nothing makes {B}, so the {U}
// pays the pip and the {B} floats for the held card.
func TestFloatingHybridSpendsTheHeldColourALandRemakes(t *testing.T) {
	g, me, _ := tap84PoolBoard(t, "BU", "Mountain", "Plains", "Island", "Mountain")
	held := effectstest.HandSpell(me, "Held Dimir Sorcery", "Sorcery", "{U}{B}")
	gatewarden := effectstest.HandCardOf(g, me, "Oona's Gatewarden", "Creature — Faerie Soldier", "{U/B}", tap84GatewardenOracle)
	if err := g.CastSpell(me.ID, gatewarden, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("Oona's Gatewarden: %v", err)
	}
	if got := tap84Floating(g, me); got != "B" {
		t.Errorf("floating after the Gatewarden = %q, want %q", got, "B")
	}
	effectstest.ResolveTopOfStack(t, g)
	if err := g.CastSpell(me.ID, held, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("the held {U}{B} after the Gatewarden: %v", err)
	}
}
