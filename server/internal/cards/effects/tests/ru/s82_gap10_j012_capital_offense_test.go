package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap10_j012_capital_offense_test.go — S82 GAP10 batch j012 (seam
// S10-11): capital offense counts the capital letters of a card's rules
// text, and of a token's printed text.

const j012Capital = "4eec3b12-7177-45cd-af3f-6bdca657d274"

func TestJ012CapitalOffenseIsFullWithNoCaveats(t *testing.T) {
	spec, ok := effects.Lookup(j012Capital)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("registered %v, completeness %v, caveats %v", ok, spec.Completeness, spec.Caveats)
	}
}

// j012CastCapitalOffense casts capital offense on target and resolves it.
func j012CastCapitalOffense(t *testing.T, g *game.Game, me *game.Player, target uuid.UUID) {
	t.Helper()
	spell := effectstest.HandCardOf(g, me, "capital offense", "instant", "{2}{B}{B}", j012Capital)
	effectstest.FloatMana(t, g, me, "{B}{B}{B}{B}")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: target}}}); err != nil {
		t.Fatalf("cast capital offense: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

func j012Game(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	return g, g.Seats[0], g.Seats[1]
}

const j012BigOracle = "00000000-0000-4000-8000-00000000c0de"

// A card's Oracle text: "Flying\nWhen This enters, Target player Draws a
// card. (Reminder: {T}: Add {G}.)" has five capitals outside reminder text
// and mana symbols.
func TestJ012CapitalOffenseCountsTheTargetsRulesText(t *testing.T) {
	effectstest.InstallOracleFacts(t, effectstest.FakeOracleFacts{
		j012BigOracle: {Name: "Big Test", Text: "Flying\nWhen This enters, Target player Draws a card. (Reminder: {T}: Add {G}.)"},
	})
	g, me, opp := j012Game(t)
	big := effectstest.SeedPermanentWithOracle(g, opp.ID, "Big Test", "Creature — Giant", j012BigOracle)
	g.WithWriteLock(func() {
		c := effectstest.RvBattlefieldCard(g, big)
		c.Power, c.Toughness = 6, 6
	})
	j012CastCapitalOffense(t, g, me, big)
	if p, tough := effectstest.EffectivePTOf(t, g, big); p != 1 || tough != 1 {
		t.Errorf("after capital offense %d/%d, want 1/1 (-5/-5)", p, tough)
	}
}

// A token that is no copy: with no printing known, the keyword line its
// template prints ("Flying") is its text.
func TestJ012CapitalOffenseCountsATokensKeywordLine(t *testing.T) {
	g, me, opp := j012Game(t)
	var angel uuid.UUID
	g.WithWriteLock(func() {
		if err := g.CreateTokenForEffect(opp.ID, effects.TokenCard("4/4 white Angel with flying"), 1); err != nil {
			t.Fatalf("create: %v", err)
		}
		for _, c := range g.Battlefield.Cards {
			if c.Name == "Angel" {
				angel = c.InstanceID
			}
		}
	})
	j012CastCapitalOffense(t, g, me, angel)
	if p, tough := effectstest.EffectivePTOf(t, g, angel); p != 3 || tough != 3 {
		t.Errorf("Angel token after capital offense %d/%d, want 3/3", p, tough)
	}
}

// A token drawn with a printed token card reads that printing's text.
func TestJ012CapitalOffenseReadsATokensPrinting(t *testing.T) {
	const printing = "00000000-0000-4000-8000-0000000071c0"
	effectstest.InstallOracleFacts(t, effectstest.FakeOracleFacts{
		printing: {Name: "Construct", Text: "This creature gets +1/+1 for each Artifact You control."},
	})
	g, me, opp := j012Game(t)
	var tok uuid.UUID
	g.WithWriteLock(func() {
		tmpl := effects.TokenCard("2/2 white Knight with vigilance")
		if err := g.CreateTokenForEffect(opp.ID, tmpl, 1); err != nil {
			t.Fatalf("create: %v", err)
		}
		for i := range g.Battlefield.Cards {
			if c := &g.Battlefield.Cards[i]; c.Name == "Knight" {
				tok = c.InstanceID
				c.ScryfallID, c.TokenArtOnly = printing, true
			}
		}
	})
	// "This", "Artifact", "You": three, not the one of "Vigilance", so the
	// 2/2 dies at -1/-1.
	j012CastCapitalOffense(t, g, me, tok)
	if effectstest.AnnOnBattlefield(g, tok) {
		t.Errorf("the Knight token survived: read %d capitals", 1)
	}
	// The same token with one capital ("Vigilance") would have lived: the
	// printing is what was read.
	g2, me2, opp2 := j012Game(t)
	var kn uuid.UUID
	g2.WithWriteLock(func() {
		_ = g2.CreateTokenForEffect(opp2.ID, effects.TokenCard("2/2 white Knight with vigilance"), 1)
		for _, c := range g2.Battlefield.Cards {
			if c.Name == "Knight" {
				kn = c.InstanceID
			}
		}
	})
	j012CastCapitalOffense(t, g2, me2, kn)
	if p, tough := effectstest.EffectivePTOf(t, g2, kn); p != 1 || tough != 1 {
		t.Errorf("Knight token with no printing after capital offense %d/%d, want 1/1", p, tough)
	}
}

// No capital letters: a vanilla creature with no text, and one that lost all
// abilities, are untouched.
func TestJ012CapitalOffenseLeavesATextlessCreature(t *testing.T) {
	effectstest.InstallOracleFacts(t, effectstest.FakeOracleFacts{
		j012BigOracle: {Name: "Big Test", Text: "Flying"},
	})
	g, me, opp := j012Game(t)
	big := effectstest.SeedPermanentWithOracle(g, opp.ID, "Big Test", "Creature — Giant", j012BigOracle)
	g.WithWriteLock(func() {
		g.RegisterScopedEffectForEffect(big, g.PinnedObjectsLocked(big), []game.Mod{game.LoseAllAbilitiesMod()}, game.IndefiniteDuration(), "test — loses all abilities")
	})
	j012CastCapitalOffense(t, g, me, big)
	if p, tough := effectstest.EffectivePTOf(t, g, big); p != 1 || tough != 4 {
		t.Errorf("after capital offense %d/%d, want 1/4 untouched", p, tough)
	}
}
