package testsex

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// excess_damage_deathtouch_test.go: any damage past the first is excess
// when its source has deathtouch (CR 120.4a, CR 702.2). Each card here
// used to work out lethal damage from toughness alone.

// excessBoard is a 5/5 of mine with deathtouch and a 5/5 of theirs: 4 of
// the 5 damage is excess, where a plain 5/5 deals none.
func excessBoard(g *game.Game, deathtouch bool) (me, opp *game.Player, targets []game.TargetRef) {
	me, opp = g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	push := func(p *game.Player, name string, keywords ...string) uuid.UUID {
		return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
			InstanceID: uuid.New(), Name: name, TypeLine: "Creature — Snake", Keywords: keywords,
			Power: 5, Toughness: 5, Owner: p.ID, Controller: p.ID,
		})
	}
	var kw []string
	if deathtouch {
		kw = []string{"deathtouch"}
	}
	mine, theirs := push(me, "Mine", kw...), push(opp, "Theirs")
	return me, opp, []game.TargetRef{{Kind: game.TargetCard, ID: mine}, {Kind: game.TargetCard, ID: theirs, Slot: 1}}
}

func TestDeathtouchMakesTheRestExcess(t *testing.T) {
	for _, tc := range []struct {
		name, typeLine string
		// excess is what the card made of the excess damage.
		excess func(t *testing.T, g *game.Game, me, opp *game.Player) int
	}{
		{"Windswift Slice", "Instant", func(_ *testing.T, g *game.Game, me, _ *game.Player) int {
			return effectstest.B43TokensNamed(g, me.ID, "Elf Warrior")
		}},
		{"The Last Agni Kai", "Instant", func(_ *testing.T, _ *game.Game, me, _ *game.Player) int {
			return me.ManaPool.CountColor("R")
		}},
	} {
		for _, deathtouch := range []bool{true, false} {
			g := effectstest.NewCatalogGame(t)
			effectstest.AdvanceToMain(t, g)
			me, opp, targets := excessBoard(g, deathtouch)
			effectstest.CastCatalogSpell(t, g, tc.name, tc.typeLine, effectstest.OracleNamed(t, tc.name), targets)
			effectstest.PassPriorityAroundTable(t, g)
			want := 0
			if deathtouch {
				want = 4
			}
			if got := tc.excess(t, g, me, opp); got != want {
				t.Errorf("%s, deathtouch %v: %d from excess damage, want %d", tc.name, deathtouch, got, want)
			}
		}
	}
}

func TestContestOfClawsDiscoversTheDeathtouchExcess(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, _, targets := excessBoard(g, true)
	hit := effectstest.DiscoverLibrary(me, 4)
	effectstest.CastCatalogSpell(t, g, "Contest of Claws", "Sorcery", effectstest.ContestOfClawsOracle, targets)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.ExpectDiscovered(t, g, me.ID, hit)
}

func TestRhinosRampageSeesTheDeathtouchExcess(t *testing.T) {
	for _, deathtouch := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me, opp, targets := excessBoard(g, deathtouch)
		// +1/+0 makes it a 6/5, so the plain one needs a bigger victim.
		if err := g.AddCounter(targets[1].ID, game.CounterPlusOne, 1); err != nil {
			t.Fatal(err)
		}
		effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Rock",
			TypeLine: "Artifact", ManaCost: "{2}", Owner: opp.ID, Controller: opp.ID})
		effectstest.CastCatalogSpell(t, g, "Rhino's Rampage", "Sorcery", effectstest.OracleNamed(t, "Rhino's Rampage"), targets)
		effectstest.PassPriorityAroundTable(t, g)
		if asked := effectstest.LatestPickTarget(g, me.ID) != nil; asked != deathtouch {
			t.Errorf("deathtouch %v: asked for an artifact to destroy %v", deathtouch, asked)
		}
	}
}

// The split is made before the damage, so the creature is dealt just 1.
func TestRavenousTyrannosaurusWithDeathtouchSendsAllButOneOn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	rex := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Ravenous Tyrannosaurus", TypeLine: "Creature — Dinosaur", OracleID: effectstest.OracleNamed(t, "Ravenous Tyrannosaurus"),
		Keywords: []string{"deathtouch"}, Power: 6, Toughness: 6, Owner: me.ID, Controller: me.ID,
	})
	victim := effectstest.PushVanillaCreature(g, opp.ID, "Wall", 0, 5)
	effectstest.DeclareAttack(t, g, opp.ID, rex)
	effectstest.PickCard(t, g, me.ID, victim)
	life := opp.Life
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.BattlefieldHas(g, victim) {
		t.Error("the Wall survived deathtouch damage")
	}
	if got := life - opp.Life; got != 5 {
		t.Errorf("its controller took %d excess damage, want 5 of 6", got)
	}
}

// Damage from a source with wither marks nothing (CR 120.3d), and is still
// excess past lethal: Magmatic Galleon makes its Treasure.
func TestMagmaticGalleonCountsExcessWitherDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushPermanentForTest(g, me.ID, "Magmatic Galleon", effectstest.OracleNamed(t, "Magmatic Galleon"), "Artifact — Vehicle")
	wither := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Scarecrow",
		TypeLine: "Creature — Scarecrow", Keywords: []string{"wither"}, Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
	victim := effectstest.PushVanillaCreature(g, opp.ID, "Bear", 2, 2)
	g.WithWriteLock(func() {
		if err := g.DealDamageToCreatureForEffect(wither, victim, 5); err != nil {
			t.Fatal(err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.B43TokensNamed(g, me.ID, "Treasure"); n != 1 {
		t.Errorf("%d Treasures, want 1 for the 3 excess damage", n)
	}
}
