package testsu

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// xeketh_revenist_faithful_test.go — #6537: Xeketh, Revenist Faithful
// gives each sea monster spell its controller casts emerge at its mana
// cost (Herigast's granted emerge, narrowed), and loots whenever a
// creature it controls enters having emerged.

const xekethOracle = "b08dc5e4-04fc-48ae-a5f8-7d6cbad00a74"

// xekethOnBattlefield puts Xeketh on `owner`'s battlefield.
func xekethOnBattlefield(g *game.Game, owner uuid.UUID) uuid.UUID {
	return effectstest.ApaPush(g, owner, owner, game.Card{Name: "Xeketh, Revenist Faithful", OracleID: xekethOracle,
		TypeLine: "Legendary Creature — Squid Warlock", ManaCost: "{1}{B}{G}{U}", Power: 3, Toughness: 3})
}

// xekethLibrary gives `p` cards to draw.
func xekethLibrary(g *game.Game, p *game.Player, n int) {
	g.WithWriteLock(func() {
		for i := 0; i < n; i++ {
			effectstest.PushLibraryCardForTest(p, game.Card{Name: "Island", TypeLine: "Basic Land — Island"})
		}
	})
}

// xekethCastGranted casts `card` for the granted emerge over `sac`.
func xekethCastGranted(g *game.Game, p *game.Player, card, sac uuid.UUID) error {
	return g.CastSpell(p.ID, card, game.CastSpellParams{
		AlternativeCost: effects.GrantedAltCostEmerge, AltCostIDs: []uuid.UUID{sac},
	})
}

// xekethHandSize reads `p`'s hand size under the lock.
func xekethHandSize(g *game.Game, p *game.Player) int {
	var n int
	g.ReadSnapshot(func() { n = len(p.Hand.Cards) })
	return n
}

func TestXekethDeclaresItsGrantAndTrigger(t *testing.T) {
	spec, ok := effects.Lookup(xekethOracle)
	if !ok {
		t.Fatal("Xeketh is not registered")
	}
	if spec.Completeness != effects.CompletenessFull {
		t.Errorf("completeness %v, want Full", spec.Completeness)
	}
	if len(spec.GrantedAlternativeCosts) != 1 {
		t.Fatalf("granted %+v, want one", spec.GrantedAlternativeCosts)
	}
	gr := spec.GrantedAlternativeCosts[0]
	if gr.Offer.Key != effects.GrantedAltCostEmerge || !gr.PricedAtManaCost || gr.Spells.CreatureOnly {
		t.Errorf("granted %+v, want the emerge priced at the mana cost, not narrowed to creature spells", gr)
	}
	var types []string
	for _, f := range gr.SpellsAnyOf {
		types = append(types, f.CreatureType)
	}
	want := []string{"Kraken", "Leviathan", "Octopus", "Serpent", "Whale"}
	if len(types) != len(want) {
		t.Fatalf("sea monster types %v, want %v", types, want)
	}
	for i := range want {
		if types[i] != want[i] {
			t.Errorf("sea monster types %v, want %v", types, want)
			break
		}
	}
	if len(spec.Triggered) != 1 {
		t.Fatalf("%d triggered abilities, want 1", len(spec.Triggered))
	}
	// #9597: the loot of an emerged creature, at a frequency of its own.
	if got, want := spec.Triggered[0].Purpose, (game.Purpose{Fires: game.FiresCreatureEmerges, Draws: 2, Discards: 1}); got != want {
		t.Errorf("trigger purpose %+v, want %+v", got, want)
	}
}

// The grant reaches sea monster spells, at their own mana cost reduced
// by the sacrificed creature's mana value, and nothing else: not another
// creature type, and not an opponent's sea monster.
func TestXekethGivesSeaMonsterSpellsEmergeAtTheirManaCost(t *testing.T) {
	g, me, opp := effectstest.EmergeTable(t)
	xekethOnBattlefield(g, me.ID)
	kraken := effectstest.HandCardOf(g, me, "Test Kraken", "Creature — Kraken", "{5}{U}{U}", "")
	whale := effectstest.HandCardOf(g, me, "Test Whale", "Creature — Whale", "{4}{U}", "")
	bear := effectstest.HandCardOf(g, me, "Test Bear", "Creature — Bear", "{1}{G}", "")
	four := effectstest.EmergeFodder(g, me.ID, "Four", "{4}", 4, 4)

	o, ok := effectstest.HandOffers(t, g, me, kraken)[effects.GrantedAltCostEmerge]
	if !ok {
		t.Fatal("no granted emerge on a Kraken spell")
	}
	if o.Label != "Emerge {5}{U}{U} (Xeketh, Revenist Faithful)" || !o.ReducesByManaValue {
		t.Errorf("offer %+v, want Emerge {5}{U}{U} reduced by the sacrifice", o)
	}
	if got := o.SacrificePrices[four.String()]; got.Price != "{1}{U}{U}" {
		t.Errorf("price over a four-drop: %+v, want {1}{U}{U}", got)
	}
	if _, ok := effectstest.HandOffers(t, g, me, whale)[effects.GrantedAltCostEmerge]; !ok {
		t.Error("a Whale spell was not given emerge")
	}
	if _, ok := effectstest.HandOffers(t, g, me, bear)[effects.GrantedAltCostEmerge]; ok {
		t.Error("a Bear spell was given emerge")
	}
	theirs := effectstest.HandCardOf(g, opp, "Their Kraken", "Creature — Kraken", "{5}{U}{U}", "")
	if _, ok := effectstest.HandOffers(t, g, opp, theirs)[effects.GrantedAltCostEmerge]; ok {
		t.Error("an opponent's Kraken spell was given emerge")
	}
	if err := xekethCastGranted(g, me, bear, four); err == nil {
		t.Error("a Bear was cast for the granted emerge cost")
	}
}

// A sea monster that emerged through the grant loots as it enters: draw
// two, then discard one of the controller's choice.
func TestXekethLootsWhenASeaMonsterEmerges(t *testing.T) {
	g, me, _ := effectstest.EmergeTable(t)
	xekethOnBattlefield(g, me.ID)
	xekethLibrary(g, me, 3)
	kraken := effectstest.HandCardOf(g, me, "Test Kraken", "Creature — Kraken", "{5}{U}{U}", "")
	four := effectstest.EmergeFodder(g, me.ID, "Four", "{4}", 4, 4)
	if err := xekethCastGranted(g, me, kraken, four); err != nil {
		t.Fatalf("granted emerge: %v", err)
	}
	if !me.Graveyard.Contains(four) {
		t.Error("the four-drop was not sacrificed")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.FindBattlefieldCardForTest(g, kraken) == nil {
		t.Fatal("the Kraken did not resolve")
	}
	if got := xekethHandSize(g, me); got != 2 {
		t.Fatalf("hand = %d, want 2 drawn before the discard", got)
	}
	var discard uuid.UUID
	g.ReadSnapshot(func() { discard = me.Hand.Cards[0].InstanceID })
	effectstest.AnswerDiscard(t, g, me.ID, discard)
	if got := xekethHandSize(g, me); got != 1 {
		t.Errorf("hand = %d, want 1 after drawing two and discarding one", got)
	}
	if !me.Graveyard.Contains(discard) {
		t.Error("the chosen card was not discarded")
	}
}

// A creature's own printed emerge counts ("if it emerged" is any emerge
// cost), whatever its creature type.
func TestXekethCountsAPrintedEmerge(t *testing.T) {
	g, me, _ := effectstest.EmergeTable(t)
	xekethOnBattlefield(g, me.ID)
	xekethLibrary(g, me, 3)
	gryff := effectstest.HandCardOf(g, me, "Wretched Gryff", "Creature — Eldrazi Hippogriff", "{7}", effectstest.WretchedGryffOracle)
	two := effectstest.EmergeFodder(g, me.ID, "Two", "{2}", 2, 2)
	if err := effectstest.CastEmerge(g, me, gryff, two, false); err != nil {
		t.Fatalf("emerge: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.DiscardChoiceFor(g, me.ID) == nil {
		t.Fatal("no discard asked: Xeketh did not trigger on an emerged Gryff")
	}
}

// A sea monster cast for its mana cost did not emerge, and nothing
// triggers.
func TestXekethIgnoresACreatureThatDidNotEmerge(t *testing.T) {
	g, me, _ := effectstest.EmergeTable(t)
	xeketh := xekethOnBattlefield(g, me.ID)
	xekethLibrary(g, me, 3)
	kraken := effectstest.HandCardOf(g, me, "Test Kraken", "Creature — Kraken", "{5}{U}{U}", "")
	if err := g.CastSpell(me.ID, kraken, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.FindBattlefieldCardForTest(g, kraken) == nil {
		t.Fatal("the Kraken did not resolve")
	}
	var triggered bool
	g.ReadSnapshot(func() { triggered = effectstest.TriggerOnStack(g, xeketh) != nil })
	if triggered || effectstest.DiscardChoiceFor(g, me.ID) != nil || xekethHandSize(g, me) != 0 {
		t.Error("Xeketh triggered on a creature cast for its mana cost")
	}
}
