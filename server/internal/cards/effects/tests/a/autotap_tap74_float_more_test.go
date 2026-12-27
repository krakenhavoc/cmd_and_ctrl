package testsa

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap74_float_more_test.go — tap74, #8734. A source that makes two
// mana at once pays a two-mana cost exactly, and the held-cards steps
// never reached the plan that taps one more source so that the spare mana
// floats for a held card the player can cast in the same main phase
// (#7905 counts that mana, #7038 allows the one more tap). Boards from
// tap74's probe over the real deck lists. A costed source's spare (a filter
// land, a Signet chain) is tap76's: autotap_tap76_float_costed_test.go.

const (
	simicGrowthChamberTap74Oracle = "046f5783-cc7b-416a-8cf6-2bcef9c2cc1a"
	mindStoneTap74Oracle          = "c97361b5-af16-4a7b-af85-a429dbaf4ad2"
	golgariRotFarmOracle          = "1b301478-b14f-4ef8-94e6-9647d582eabe"
	darkmossBridgeOracle          = "2065cada-4078-41c4-9e06-2460d2a2e8ee"
)

var (
	tap74Chamber   = tap74Source{"Simic Growth Chamber", "Land", simicGrowthChamberTap74Oracle}
	tap74MindStone = tap74Source{"Mind Stone", "Artifact", mindStoneTap74Oracle}
	tap74Forest    = tap74Source{"Forest", "Basic Land — Forest", ""}
	tap74RotFarm   = tap74Source{"Golgari Rot Farm", "Land", golgariRotFarmOracle}
	tap74Darkmoss  = tap74Source{"Darkmoss Bridge", "Artifact Land", darkmossBridgeOracle}
)

// Jump Scare's board (probe trial 316): Stratus Dancer's {1}{U} with
// Elvish Mystic held. The Chamber's {U} and Mind Stone pay; its {G} floats
// and pays for the Elf.
func TestAutoTapFloatsABounceLandsSpareForAHeldCard(t *testing.T) {
	g, me, ids := tap74Board(t, tap74Chamber, tap74MindStone)
	dancer := effectstest.HandCardOf(g, me, "Stratus Dancer", "Creature — Djinn Monk", "{1}{U}", "")
	elf := effectstest.HandCardOf(g, me, "Elvish Mystic", "Creature — Elf Druid", "{G}", "")
	if err := g.CastSpell(me.ID, dancer, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("Stratus Dancer: %v", err)
	}
	if !tap74Tapped(g, ids["Mind Stone"]) {
		t.Error("Mind Stone stayed untapped: the Chamber's {G} paid the {1}, and Elvish Mystic is stranded")
	}
	effectstest.ResolveTopOfStack(t, g)
	if !tap74Offered(g, me, elf) {
		t.Fatal("Elvish Mystic is not offered after Stratus Dancer resolves")
	}
	if err := g.CastSpell(me.ID, elf, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("Elvish Mystic: %v", err)
	}
}

// Death Toll's board (probe trial 1347): Bitter Triumph's {1}{B} with
// Beast Whisperer's {2}{G}{G} held. Golgari Rot Farm's {B} and Mind Stone
// pay, its {G} floats, and Darkmoss Bridge and Sol Ring make the rest.
func TestAutoTapFloatsARotFarmsGreenForAHeldCreature(t *testing.T) {
	g, me, _ := tap74Board(t, tap74Darkmoss, tap74MindStone, tap74RotFarm, tap74SolRing, tap74Vessel)
	triumph := effectstest.HandCardOf(g, me, "Bitter Triumph", "Instant", "{1}{B}", "")
	whisperer := effectstest.HandCardOf(g, me, "Beast Whisperer", "Creature — Elf Druid", "{2}{G}{G}", "")
	if err := g.CastSpell(me.ID, triumph, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("Bitter Triumph: %v", err)
	}
	effectstest.ResolveTopOfStack(t, g)
	if !tap74Offered(g, me, whisperer) {
		t.Fatal("Beast Whisperer is not offered: both {G} must survive the {1}{B}")
	}
}

// Guard: with nothing held the Chamber pays {1}{U} alone and nothing
// floats.
func TestAutoTapPaysWithABounceLandAloneWithNothingHeld(t *testing.T) {
	g, me, ids := tap74Board(t, tap74Chamber, tap74MindStone)
	dancer := effectstest.HandCardOf(g, me, "Stratus Dancer", "Creature — Djinn Monk", "{1}{U}", "")
	if err := g.CastSpell(me.ID, dancer, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("Stratus Dancer: %v", err)
	}
	if tap74Tapped(g, ids["Mind Stone"]) || me.ManaPool.Total() != 0 {
		t.Errorf("Mind Stone tapped %v, pool %v: with nothing held the Chamber pays alone", tap74Tapped(g, ids["Mind Stone"]), me.ManaPool)
	}
}

// Guard: a Forest already pays the held {G}, so the Chamber still pays
// alone and Mind Stone stays up.
func TestAutoTapFloatsNothingWhenAnotherSourcePaysTheHeldCard(t *testing.T) {
	g, me, ids := tap74Board(t, tap74Chamber, tap74MindStone, tap74Forest)
	dancer := effectstest.HandCardOf(g, me, "Stratus Dancer", "Creature — Djinn Monk", "{1}{U}", "")
	effectstest.HandCardOf(g, me, "Elvish Mystic", "Creature — Elf Druid", "{G}", "")
	if err := g.CastSpell(me.ID, dancer, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("Stratus Dancer: %v", err)
	}
	if tap74Tapped(g, ids["Mind Stone"]) || tap74Tapped(g, ids["Forest"]) || me.ManaPool.Total() != 0 {
		t.Errorf("Mind Stone tapped %v, Forest tapped %v, pool %v: want the Chamber alone",
			tap74Tapped(g, ids["Mind Stone"]), tap74Tapped(g, ids["Forest"]), me.ManaPool)
	}
}

// Guard: on an opponent's turn a held sorcery-speed creature can't use
// mana floated now, so an instant's {1}{U} is paid by the Chamber alone.
func TestAutoTapFloatsNothingForAHeldCardOfALaterStep(t *testing.T) {
	g, me, ids := tap74Board(t, tap74Chamber, tap74MindStone)
	effectstest.AdvanceToMainOf(t, g, 1)
	trick := effectstest.HandCardOf(g, me, "Test Trick", "Instant", "{1}{U}", "")
	effectstest.HandCardOf(g, me, "Elvish Mystic", "Creature — Elf Druid", "{G}", "")
	if err := g.CastSpell(me.ID, trick, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("trick: %v", err)
	}
	if tap74Tapped(g, ids["Mind Stone"]) || me.ManaPool.Total() != 0 {
		t.Errorf("Mind Stone tapped %v, pool %v: the Elf can't be cast before the pool empties", tap74Tapped(g, ids["Mind Stone"]), me.ManaPool)
	}
}
