package testscm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// A copy of a permanent spell copies the alternative cost paid for it (CR
// 707.10), and the token it becomes can say what costs were paid (CR
// 400.7d): "When this creature enters, if its spectacle cost was paid, each
// opponent discards a card" holds for the token too.

const copyAltCostRafterDemon = "2e7a03ac-44bb-45f1-b209-85fc3b6e90d3"

// copyAltCostCast casts Rafter Demon for `alt` ("" is its mana cost) after an
// opponent lost life, and returns the spell.
func copyAltCostCast(t *testing.T, g *game.Game, alt string) uuid.UUID {
	t.Helper()
	me := g.Seats[0]
	effectstest.ToMainForCost(t, g)
	g.WithWriteLock(func() {
		if err := g.ChangePlayerLifeForEffect(uuid.Nil, g.Seats[1].ID, -1); err != nil {
			t.Fatal(err)
		}
	})
	id := effectstest.HandCardFull(me, "Rafter Demon", "Creature — Demon", "{2}{B}{R}", copyAltCostRafterDemon, []string{"B", "R"})
	effectstest.FloatForTest(g, me, "CCBRB")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, AlternativeCost: alt}); err != nil {
		t.Fatalf("cast for %q: %v", alt, err)
	}
	return id
}

func copyAltCostAsked(g *game.Game) int {
	n := 0
	for _, opp := range g.Seats[1:] {
		if effectstest.DiscardChoiceFor(g, opp.ID) != nil {
			n++
		}
	}
	return n
}

// Control, passes today: the card itself, cast for spectacle.
func TestCopyAltCostControlTheSpectacledDemonItself(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	copyAltCostCast(t, g, "spectacle")
	effectstest.PassPriorityAroundTable(t, g)
	if n := copyAltCostAsked(g); n != 3 {
		t.Fatalf("%d opponents asked to discard, want 3", n)
	}
}

// The original is countered so that only the copy's token enters.
func TestATokenFromACopiedSpectacleSpellHasItsSpectacleCostPaid(t *testing.T) {
	for _, c := range []struct {
		alt  string
		want int
	}{{"", 0}, {"spectacle", 3}} { // "" is a control, passes today
		g := effectstest.NewCatalogGame(t)
		spell := copyAltCostCast(t, g, c.alt)
		effectstest.CopyTheSpell(t, g, g.Seats[0], spell)
		effectstest.CounterNow(t, g, spell)
		effectstest.PassPriorityAroundTable(t, g)
		if tokens, _ := effectstest.CopiesOnBattlefield(g, "Rafter Demon"); len(tokens) != 1 {
			t.Fatalf("cast for %q: %d tokens, want 1", c.alt, len(tokens))
		}
		if n := copyAltCostAsked(g); n != c.want {
			t.Errorf("cast for %q: the token's trigger asked %d opponents to discard, want %d", c.alt, n, c.want)
		}
	}
}

// copyAltCostResolveOnlyTheCopy copies `spell`, counters the original and
// resolves the copy, returning its token.
func copyAltCostResolveOnlyTheCopy(t *testing.T, g *game.Game, me *game.Player, spell uuid.UUID, name string) game.Card {
	t.Helper()
	effectstest.CopyTheSpell(t, g, me, spell)
	effectstest.CounterNow(t, g, spell)
	effectstest.PassPriorityAroundTable(t, g)
	tokens, _ := effectstest.CopiesOnBattlefield(g, name)
	if len(tokens) != 1 {
		t.Fatalf("%d %s tokens, want 1", len(tokens), name)
	}
	return tokens[0]
}

// Adipose Offspring: "If this creature's emerge cost was paid, instead create
// X of those tokens, where X is the sacrificed creature's toughness." The
// token reads the creature the original's cost sacrificed (CR 707.10).
func TestATokenFromACopiedEmergeSpellReadsTheSacrificedCreature(t *testing.T) {
	g, me, _ := effectstest.EmergeTable(t)
	wall := effectstest.EmergeFodder(g, me.ID, "Wall", "{3}", 0, 4)
	off := effectstest.HandCardOf(g, me, "Adipose Offspring", "Creature — Alien", "{3}{W}", effectstest.AdiposeOffspringOracle)
	if err := effectstest.CastEmerge(g, me, off, wall, false); err != nil {
		t.Fatalf("emerge: %v", err)
	}
	copyAltCostResolveOnlyTheCopy(t, g, me, off, "Adipose Offspring")
	if n, _ := effectstest.CountTokensNamed(g, me.ID, "Alien"); n != 4 {
		t.Errorf("%d Aliens, want 4 (the sacrificed Wall's toughness)", n)
	}
}

// Spiders-Man, Heroic Horde: "if they were cast using web-slinging". A copy of
// a spell isn't cast (CR 707.10), so this is not "if its cost was paid".
func TestATokenFromACopiedWebSlungSpellWasNotCast(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.ToMainForCost(t, g)
	card := effectstest.HandCardFull(me, "Spiders-Man, Heroic Horde", "Legendary Creature — Spider Hero", "{1}{G}", "d21d7557-9702-46c1-8277-42a3442084c2", []string{"G"})
	tapped := effectstest.PushTappedVanillaCreature(g, me.ID, "Tapped Bear", 2, 2)
	effectstest.FloatMana(t, g, me, "{C}{C}{C}{C}{G}{G}")
	if err := g.CastSpell(me.ID, card, game.CastSpellParams{Strict: true, AlternativeCost: "web_slinging", AltCostIDs: []uuid.UUID{tapped}}); err != nil {
		t.Fatalf("web-slinging cast: %v", err)
	}
	life := me.Life
	copyAltCostResolveOnlyTheCopy(t, g, me, card, "Spiders-Man, Heroic Horde")
	if me.Life != life {
		t.Errorf("the token's trigger gained %d life: it was not cast using web-slinging", me.Life-life)
	}
}

// Full Bore: "If that creature was cast for its warp cost, it also gains
// trample and haste until end of turn."
func TestFullBoreOnATokenFromACopiedWarpSpell(t *testing.T) {
	const wormOracle, fullBore = "test-copy-alt-cost-warp", "4b96d003-d3b4-4181-9f50-06a3e6eb1916"
	effectstest.RegisterForTest(t, effects.Spec{
		OracleID: wormOracle, Name: "Test Worm", Completeness: effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Warp("{R}")},
	})
	for _, copied := range []bool{false, true} { // false is the control, passes today
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.ToMainForCost(t, g)
		worm := effectstest.HandCardFull(me, "Test Worm", "Creature — Worm", "{4}{R}", wormOracle, []string{"R"})
		g.WithWriteLock(func() {
			for i := range me.Hand.Cards {
				if me.Hand.Cards[i].InstanceID == worm {
					me.Hand.Cards[i].Power, me.Hand.Cards[i].Toughness = 3, 3
				}
			}
		})
		effectstest.FloatForTest(g, me, "R")
		if err := g.CastSpell(me.ID, worm, game.CastSpellParams{Strict: true, AlternativeCost: "warp"}); err != nil {
			t.Fatalf("warp cast: %v", err)
		}
		target := worm
		if copied {
			target = copyAltCostResolveOnlyTheCopy(t, g, me, worm, "Test Worm").InstanceID
		} else {
			effectstest.PassPriorityAroundTable(t, g)
		}
		effectstest.CastCatalogSpell(t, g, "Full Bore", "Instant", fullBore, effectstest.CardRefs(target))
		effectstest.PassPriorityAroundTable(t, g)
		if got := effectstest.HasEffectiveKeyword(t, g, target, "trample"); got != !copied {
			t.Errorf("copied %v: Full Bore gave trample %v, want %v", copied, got, !copied)
		}
	}
}
