package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// titanias_song_test.go — Titania's Song (Antiquities, S82 #5640), played
// through the engine with the real catalog entry. The seam is
// game/static_outlives_source.go.

const (
	titaniasSongOracle = "30ac0f06-3dd3-4827-8136-4cf8adbf9b12"
	titaniasSolRing    = "6ad8011d-3471-4369-9d68-b264cc027487"
)

func TestTitaniasSongIsRegisteredAndWhole(t *testing.T) {
	effectstest.RequireFullNoCaveats(t, titaniasSongOracle, "Titania's Song")
}

// castTitaniasSong casts the Song from hand for {3}{G} and resolves it.
func castTitaniasSong(t *testing.T, g *game.Game, me *game.Player) uuid.UUID {
	t.Helper()
	effectstest.ToMainForCost(t, g)
	id := effectstest.HandCardFull(me, "Titania's Song", "Enchantment", "{3}{G}", titaniasSongOracle, []string{"G"})
	effectstest.FloatMana(t, g, me, "{C}{C}{C}{G}")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast Titania's Song: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(id) {
		t.Fatal("Titania's Song did not resolve")
	}
	return id
}

// underSong reports whether an artifact is an artifact creature with
// power and toughness equal to its mana value and no flying.
func underSong(t *testing.T, g *game.Game, id uuid.UUID, mv int) bool {
	t.Helper()
	c := effectstest.GaLayered(t, g, id)
	if !c.IsCreature() {
		return false
	}
	if p, tough := effectstest.EffectivePTOf(t, g, id); p != mv || tough != mv {
		t.Errorf("%s is %d/%d, want %d/%d", c.Name, p, tough, mv, mv)
	}
	return c.IsArtifact()
}

func TestTitaniasSongAnimatesEachNoncreatureArtifactAndStripsItsAbilities(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	relic := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Winged Relic", TypeLine: "Artifact", ManaCost: "{4}", Keywords: []string{"flying"}})
	ring := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Sol Ring", TypeLine: "Artifact", ManaCost: "{1}", OracleID: titaniasSolRing})
	golem := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Golem", TypeLine: "Artifact Creature — Golem", ManaCost: "{6}", Power: 2, Toughness: 2, Keywords: []string{"flying"}})
	aura := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Plain Enchantment", TypeLine: "Enchantment", ManaCost: "{2}"})
	castTitaniasSong(t, g, me)

	if !underSong(t, g, relic, 4) {
		t.Error("an opponent's noncreature artifact is not a 4/4 artifact creature")
	}
	if effectstest.HasEffectiveKeyword(t, g, relic, "flying") {
		t.Error("the animated artifact kept flying: it loses all abilities")
	}
	if !underSong(t, g, ring, 1) {
		t.Error("Sol Ring is not a 1/1 artifact creature")
	}
	effectstest.UntapForTest(g, ring)
	if err := g.ActivateManaAbility(me.ID, ring, 0, game.ManaAbilityParams{}); err == nil {
		t.Error("Sol Ring's mana ability still works: it loses all abilities")
	}
	if p, tough := effectstest.EffectivePTOf(t, g, golem); p != 2 || tough != 2 || !effectstest.HasEffectiveKeyword(t, g, golem, "flying") {
		t.Errorf("an artifact creature was changed: %d/%d, flying %v", p, tough, effectstest.HasEffectiveKeyword(t, g, golem, "flying"))
	}
	if effectstest.GaLayered(t, g, aura).IsCreature() {
		t.Error("a nonartifact enchantment became a creature")
	}
}

// "If this enchantment leaves the battlefield, this effect continues until
// end of turn": the same effect, over every noncreature artifact as
// artifacts come and go (owner decision 2026-11-30, option (a); CR 611.3a),
// until the cleanup step.
func TestTitaniasSongEffectContinuesUntilEndOfTurnAfterItLeaves(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	relic := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Winged Relic", TypeLine: "Artifact", ManaCost: "{3}", Keywords: []string{"flying"}})
	song := castTitaniasSong(t, g, me)
	var err error
	g.WithWriteLock(func() { err = g.DestroyPermanentForEffect(song) })
	if err != nil {
		t.Fatalf("destroy Titania's Song: %v", err)
	}
	if g.Battlefield.Contains(song) {
		t.Fatal("Titania's Song is still on the battlefield")
	}
	if !underSong(t, g, relic, 3) || effectstest.HasEffectiveKeyword(t, g, relic, "flying") {
		t.Error("the effect stopped when Titania's Song left the battlefield")
	}
	late := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Late Relic", TypeLine: "Artifact", ManaCost: "{5}", Keywords: []string{"flying"}})
	if !underSong(t, g, late, 5) || effectstest.HasEffectiveKeyword(t, g, late, "flying") {
		t.Error("an artifact that arrived after the Song left is not covered: the effect applies to whatever its text indicates")
	}
	effectstest.AdvanceToNextSeatsTurn(t, g)
	for _, id := range []uuid.UUID{relic, late} {
		if effectstest.GaLayered(t, g, id).IsCreature() || !effectstest.HasEffectiveKeyword(t, g, id, "flying") {
			t.Error("the effect outlived the turn it continued into")
		}
	}
}

// A Song that never left: its effect ends with it only when it leaves, so
// a turn passing changes nothing.
func TestTitaniasSongOnTheBattlefieldKeepsApplyingAcrossTurns(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	relic := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Winged Relic", TypeLine: "Artifact", ManaCost: "{2}"})
	castTitaniasSong(t, g, me)
	effectstest.AdvanceToNextSeatsTurn(t, g)
	if !underSong(t, g, relic, 2) {
		t.Error("the static stopped while its source is on the battlefield")
	}
}

// Strict cast refusal: {3}{G} is not paid by three mana.
func TestTitaniasSongIsNotCastForLessThanItsCost(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.ToMainForCost(t, g)
	id := effectstest.HandCardFull(me, "Titania's Song", "Enchantment", "{3}{G}", titaniasSongOracle, []string{"G"})
	effectstest.FloatMana(t, g, me, "{C}{C}{G}")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err == nil {
		t.Error("Titania's Song was cast for three mana")
	}
}
