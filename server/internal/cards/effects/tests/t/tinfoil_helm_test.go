package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tinfoil Helm (S82 gap8 g024, seam S8-12): +2/+2, protection from seven
// creature types and hybrid mana, and a draw for damage to a player with a
// conspiracy in their command zone.

const tinfoilHelmOracle = "c0c1a8f0-dca3-492a-9ad1-5a1da6d47efe"

func TestTinfoilHelmIsFull(t *testing.T) {
	spec, ok := effects.Lookup(tinfoilHelmOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec = %+v", spec)
	}
}

func tinfoilHelmTable(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	helm := effectstest.PushCatalogPermanent(g, me.ID, "Tinfoil Helm", effectstest.EquipTypeLine, tinfoilHelmOracle, false)
	effectstest.EquipTo(t, g, me.ID, helm, bear)
	return g, me, opp, bear
}

func TestTinfoilHelmPumpsAndProtects(t *testing.T) {
	g, _, opp, bear := tinfoilHelmTable(t)
	c := effectstest.LayeredCard(t, g, bear)
	if c.Effective().Power != 4 || c.Effective().Toughness != 4 {
		t.Fatalf("equipped bear is %d/%d, want 4/4", c.Effective().Power, c.Effective().Toughness)
	}
	for _, tc := range []struct {
		name, typeLine, cost string
		protected            bool
	}{
		{"Yeti", "Creature — Yeti", "{2}{R}", true},
		{"Robot", "Artifact Creature — Robot", "{3}", true},
		{"Changeling", "Creature — Shapeshifter", "{1}{U}", false},
		{"Hybrid", "Creature — Elf", "{G/W}{G/W}", true},
		{"Mono hybrid", "Creature — Elf", "{2/B}", true},
		{"Phyrexian", "Creature — Horror", "{B/P}", false},
		{"Goblin", "Creature — Goblin", "{R}", false},
	} {
		src := effectstest.B12Creature(g, opp.ID, tc.name, tc.typeLine, 1, 1)
		g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, src).ManaCost = tc.cost })
		g.BumpLayerVersionForTest()
		host := effectstest.LayeredCard(t, g, bear)
		srcCard := effectstest.FindBattlefieldCardForTest(g, src)
		if got := game.ProtectedFrom(nil, &host, game.SourceCharacteristics(srcCard)); got != tc.protected {
			t.Errorf("%s %s: protected = %v, want %v", tc.name, tc.cost, got, tc.protected)
		}
	}
}

func TestTinfoilHelmDrawsForDamageToAPlayerWithAConspiracy(t *testing.T) {
	g, me, opp, bear := tinfoilHelmTable(t)
	hand := func() int { return len(g.PlayerByIDForEffect(me.ID).Hand.Cards) }

	// No conspiracy: no draw.
	before := hand()
	effectstest.DealCombatDamageToPlayer(g, bear, opp.ID, 4)
	effectstest.PassPriorityAroundTable(t, g)
	if hand() != before {
		t.Fatalf("drew with no conspiracy in the command zone")
	}

	// A face-down hidden agenda in the opponent's command zone counts.
	g.WithWriteLock(func() {
		p := g.PlayerByIDForEffect(opp.ID)
		if p.Emblems == nil {
			p.Emblems = &game.Zone{}
		}
		c := game.NewCard("Secret Summoning", opp.ID)
		c.TypeLine = "Conspiracy"
		c.FaceDown = true
		p.Emblems.Cards = append(p.Emblems.Cards, c)
	})
	before = hand()
	effectstest.DealCombatDamageToPlayer(g, bear, opp.ID, 4)
	effectstest.PassPriorityAroundTable(t, g)
	if hand() != before+1 {
		t.Fatalf("hand %d -> %d, want one draw", before, hand())
	}
	// Damage from another creature does not trigger it.
	other := effectstest.B12Creature(g, me.ID, "Other", "Creature — Bear", 2, 2)
	before = hand()
	effectstest.DealCombatDamageToPlayer(g, other, opp.ID, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if hand() != before {
		t.Fatalf("drew for another creature's damage")
	}
}
